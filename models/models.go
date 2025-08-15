package models

// Version
type SystemVersion struct {
	RestApiVersion  string `json:"rest_api_version"`
	FirmwareVersion string `json:"firmware_version"`
}

type SystemVersionResponse struct {
	SystemVersion SystemVersion `json:"system_version"`
}

// Ports

type PortsResponse struct {
	Ports []Port `json:"ports"`
}

// Struct for the "control_code" object, which can be null
type ControlCode struct {
	Quit    string `json:"quit"`
	Chooser string `json:"chooser"`
	Power   string `json:"power"`
	Portlog string `json:"portlog"`
	Pmhelp  string `json:"pmhelp"`
	Break   string `json:"break"`
}

// Struct for each "port" item in the array
type Port struct {
	LoggingLevel       string        `json:"logging_level"`
	EscapeChar         *string       `json:"escape_char"` // Pointer to string to handle null
	Label              string        `json:"label"`
	Sessions           []interface{} `json:"sessions"` // Can be an empty array, or contain various types. Use interface{} for flexibility.
	Baudrate           string        `json:"baudrate"`
	Mode               string        `json:"mode"`
	ControlCode        *ControlCode  `json:"control_code"` // Pointer to ControlCode to handle null
	Parity             string        `json:"parity"`
	PDUOutlets         interface{}   `json:"pdu_outlets"` // Can be null or an array. Use interface{} for flexibility.
	IPAlias            interface{}   `json:"ip_alias"`    // Can be null or an array. Use interface{} for flexibility.
	ID                 string        `json:"id"`
	AvailablePinouts   []string      `json:"available_pinouts"`
	TerminalEmulation  *string       `json:"terminal_emulation"` // Pointer to string to handle null
	Stopbits           string        `json:"stopbits"`
	KernelDebug        *bool         `json:"kernel_debug"` // Pointer to bool to handle null
	Pinout             string        `json:"pinout"`
	AvailableBaudrates []string      `json:"available_baudrates"`
	Name               string        `json:"name"`
	Device             string        `json:"device"`
	Databits           string        `json:"databits"`
	Portnum            int           `json:"portnum"`
	Status             string        `json:"status"`
	RawTCP             *bool         `json:"raw_tcp"`        // Pointer to bool to handle missing/null
	SingleSession      *bool         `json:"single_session"` // Pointer to bool to handle missing/null
}

// Connections

type ConnsResponse struct {
	Conns []Connection `json:"conns"`
}

// Struct for the "Address" object within "runtime_status"
type Address struct {
	ID      string `json:"id"`
	Netmask string `json:"netmask,omitempty"` // omitempty for optional fields
	Address string `json:"address,omitempty"` // omitempty for optional fields
}

// Struct for the "runtime_status" object
type RuntimeStatus struct {
	DNS1             string    `json:"dns1,omitempty"` // Can be a string with spaces
	Gateway          string    `json:"gateway"`
	ID               string    `json:"id"`
	Addresses        []Address `json:"addresses"`
	Status           string    `json:"status"`
	LastStatusChange int64     `json:"last_status_change"`
}

// Struct for the "ipv4_static_settings" object, which is optional
type IPv4StaticSettings struct {
	Address string `json:"address"`
	ID      string `json:"id"`
	Netmask string `json:"netmask"`
	Gateway string `json:"gateway,omitempty"` // Gateway is optional in static settings
}

// Struct for each "connection" item in the array
type Connection struct {
	Name               string              `json:"name"`
	RuntimeStatus      RuntimeStatus       `json:"runtime_status"`
	ID                 string              `json:"id"`
	Mode               string              `json:"mode"`
	Physif             string              `json:"physif"`
	Description        string              `json:"description,omitempty"`          // omitempty for optional field
	IPv4StaticSettings *IPv4StaticSettings `json:"ipv4_static_settings,omitempty"` // Pointer to struct to handle null/missing
}

// Struct for cellular response

type CellModemStatus struct {
	CellModem CellModem `json:"cellmodem"`
}

type CellModem struct {
	Enabled        bool     `json:"enabled"`
	IPv4Addresses  []string `json:"ipv4_addresses"`
	Sims           Sims     `json:"sims"`
	Up             bool     `json:"up"`
	Device         string   `json:"device"`
	RSSI           int      `json:"rssi"`
	Technology     string   `json:"technology"`
	SignalQuality  int      `json:"signal_quality"`
	Failover       Failover `json:"failover"`
	IMEI           string   `json:"imei"`
	IPv6Addresses  []string `json:"ipv6_addresses"`
	ModemStatus    string   `json:"modem_status"`
	FailureReason  string   `json:"failure_reason"`
	SignalStrength int      `json:"signalStrength"`
}

type Sims struct {
	Sim2           Sim    `json:"sim2"`
	FailoverStatus string `json:"failover_status"`
	ActiveSim      int    `json:"active_sim"`
	Sim1           Sim    `json:"sim1"`
}

type Sim struct {
	IMSI           string `json:"imsi"`
	SignalStrength int    `json:"signal_strength"`
	ICCID          string `json:"iccid"`
	Username       string `json:"username"`
	LastActive     int64  `json:"last_active"`
	APN            string `json:"apn"`
	Carrier        string `json:"carrier"`
	LastUpdate     int64  `json:"last_update"`
	State          string `json:"state"`
	IPType         string `json:"ip_type"`
}

type Failover struct {
	Dormant bool `json:"dormant"`
	Enabled bool `json:"enabled"`
	Active  bool `json:"active"`
}
