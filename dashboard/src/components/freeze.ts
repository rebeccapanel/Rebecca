import { useQuery } from "@tanstack/react-query";
import { fetch as apiFetch } from "service/http";

export type Freeze = {
	id: number;
	scope: "panel" | "service";
	service_id: number | null;
	mode: "time" | "full";
	started_at: number;
	ends_at: number | null;
	ended_at: number | null;
	affected_users: number;
};

export const FREEZE_QUERY_KEY = ["freeze"];

export const useFreezes = (enabled = true) =>
	useQuery({
		queryKey: FREEZE_QUERY_KEY,
		queryFn: () =>
			apiFetch<{ active: Freeze[]; history?: Freeze[] }>("/freeze"),
		enabled,
		refetchInterval: 60_000,
	});
