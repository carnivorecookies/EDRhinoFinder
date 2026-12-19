package spansh

type Power int

const (
	AislingDuval Power = iota
	ArchonDelaine
	ArissaLavingyDuval
	DentonPatreus
	EdmundMahon
	FeliciaWinters
	JeromeArcher
	LiYongRui
	NakatoKaine
	PranavAntal
	YuriGrom
	ZeminaTorval
)

func (p Power) String() string {
	return powerNames[p]
}

func ParsePower(powerStr string) (Power, error) {
	return findInMap(powerStr, powerNames)
}

var powerNames = map[Power]string{
	AislingDuval:       "Aisling Duval",
	ArchonDelaine:      "Archon Delaine",
	ArissaLavingyDuval: "A. Lavigny-Duval",
	DentonPatreus:      "Denton Patreus",
	EdmundMahon:        "Edmund Mahon",
	FeliciaWinters:     "Felicia Winters",
	JeromeArcher:       "Jerome Archer",
	LiYongRui:          "Li Yong-Rui",
	NakatoKaine:        "Nakato Kaine",
	PranavAntal:        "Pranav Antal",
	YuriGrom:           "Yuri Grom",
	ZeminaTorval:       "Zemina Torval",
}

type PowerState int

const (
	Unoccupied PowerState = iota
	Exploited
	Fortified
	Stronghold
)

func (ps PowerState) String() string {
	return powerStateNames[ps]
}

func ParsePowerState(psStr string) (PowerState, error) {
	return findInMap(psStr, powerStateNames)
}

var powerStateNames = map[PowerState]string{
	Unoccupied: "Unoccupied",
	Exploited:  "Exploited",
	Fortified:  "Fortified",
	Stronghold: "Stronghold",
}
