package user

import (
	"context"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"strings"
)

type RemoteAccessInfo struct {
	HostTag       string   `json:"host_tag"`
	HostName      string   `json:"host_name"`
	InboundTag    string   `json:"inbound_tag"`
	Remark        string   `json:"remark"`
	Server        string   `json:"server"`
	Address       string   `json:"address"`
	Port          int      `json:"port"`
	Protocol      string   `json:"protocol"`
	AuthMode      string   `json:"auth_mode"`
	Username      string   `json:"username,omitempty"`
	Password      string   `json:"password,omitempty"`
	DNS           []string `json:"dns,omitempty"`
	ClientAddress string   `json:"client_address,omitempty"`
	ServerAddress string   `json:"server_address,omitempty"`
	MTU           int      `json:"mtu,omitempty"`
	TTL           int      `json:"ttl,omitempty"`
}

func (s Service) IKEv2Infos(ctx context.Context, user UserDetail, subscriptionURL string) ([]RemoteAccessInfo, error) {
	return s.remoteAccessInfos(ctx, user, "ikev2")
}

func (s Service) AnyConnectInfos(ctx context.Context, user UserDetail, subscriptionURL string) ([]RemoteAccessInfo, error) {
	return s.remoteAccessInfos(ctx, user, "anyconnect")
}

func (s Service) SSTPInfos(ctx context.Context, user UserDetail, subscriptionURL string) ([]RemoteAccessInfo, error) {
	return s.remoteAccessInfos(ctx, user, "sstp")
}

func (s Service) GREInfos(ctx context.Context, user UserDetail, subscriptionURL string) ([]RemoteAccessInfo, error) {
	return s.remoteAccessInfos(ctx, user, "gre")
}

func (s Service) remoteAccessInfos(ctx context.Context, user UserDetail, protocol string) ([]RemoteAccessInfo, error) {
	item, err := s.repo.ConfigLinkUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if item.ServiceID == nil || *item.ServiceID <= 0 {
		return []RemoteAccessInfo{}, nil
	}
	inbounds, order, err := s.repo.ResolvedInboundsByTag(ctx)
	if err != nil {
		return nil, err
	}
	hosts, err := s.repo.hosts(ctx)
	if err != nil {
		return nil, err
	}
	item.XrayInboundsByTag, item.XrayInboundOrder, item.Hosts = inbounds, order, hosts
	if item.ServiceHostOrders == nil {
		orders, err := s.repo.serviceHostOrders(ctx, []int64{*item.ServiceID})
		if err != nil {
			return nil, err
		}
		item.ServiceHostOrders = orders[*item.ServiceID]
	}
	hosts = s.repo.personalizeConfigHosts(ctx, &item, hosts)
	if strings.TrimSpace(item.ServerIP) == "" {
		item.ServerIP = s.repo.configServerIP(ctx)
	}
	index := make(map[string]int, len(order))
	for i, tag := range order {
		index[tag] = i
	}
	selected := selectConfigHosts(hosts, item.ServiceID)
	sortConfigHosts(selected, item.ServiceHostOrders, index)
	password := ""
	if protocol == "ikev2" {
		password, err = IKEv2PasswordFromCredentialKey(item.CredentialKey)
	} else if protocol == "sstp" {
		password, err = SSTPPasswordFromCredentialKey(item.CredentialKey)
	} else if protocol == "gre" {
		password = ""
	} else {
		password, err = AnyConnectPasswordFromCredentialKey(item.CredentialKey)
	}
	if err != nil {
		return nil, err
	}
	variables := configFormatVariables(item)
	result := []RemoteAccessInfo{}
	for _, selectedHost := range selected {
		host := selectedHost.host
		inbound, ok := inbounds[host.InboundTag]
		if !ok || normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) != protocol {
			continue
		}
		vars := cloneFormatVariables(variables)
		vars["PROTOCOL"], vars["protocol"] = protocol, protocol
		remark, address, effective, ok := effectiveInboundForHost(item.Username, vars, inbound, host)
		if !ok {
			continue
		}
		settings := mapValue(inbound["settings"])
		authMode := jsonvalue.FirstNonEmpty(jsonvalue.String(settings["auth_mode"]), "password")
		if protocol == "gre" {
			authMode = "none"
		}
		info := RemoteAccessInfo{HostTag: l2tpHostTag(host, remark, address), HostName: jsonvalue.FirstNonEmpty(host.Remark, remark, address), InboundTag: host.InboundTag, Remark: remark, Server: address, Address: address, Port: jsonvalue.Int(effective["port"]), Protocol: protocol, AuthMode: authMode, DNS: stringList(settings["dns_servers"]), MTU: jsonvalue.Int(settings["mtu"]), TTL: jsonvalue.Int(settings["ttl"])}
		if protocol == "gre" {
			allocationID := item.ID*65 + 1
			addresses, addressErr := s.repo.WGIPv4Addresses(ctx, "gre:"+host.InboundTag, []int64{allocationID}, jsonvalue.String(settings["ipv4_pool_cidr"]), "")
			if addressErr != nil {
				return nil, addressErr
			}
			info.ClientAddress = addresses[allocationID]
			if server, serverErr := newWGAddressPool(jsonvalue.String(settings["ipv4_pool_cidr"]), ""); serverErr == nil {
				info.ServerAddress = server.serverAddress()
			}
		}
		if authMode != "certificate" {
			info.Username, info.Password = item.Username, password
		}
		result = append(result, info)
	}
	return result, nil
}
