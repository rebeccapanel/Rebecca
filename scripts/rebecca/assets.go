package installers

import _ "embed"

//go:embed rebecca-node-binary.sh
var NodeBinary []byte

//go:embed install_latest_xray.sh
var Xray []byte
