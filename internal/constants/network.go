package constants

type Network int64

const (
	Ethereum   Network = 1
	Optimism   Network = 10
	PolygonPoS Network = 137
	Base       Network = 8453
	Arbitrum   Network = 42161
	//Gnosis       Network = 100
	//Metis        Network = 1088
	//BSC          Network = 56
	//Linea        Network = 59144
	//Avalanche    Network = 43114
	//Blast        Network = 81457
	//PolygonZkEVM Network = 1101
	//AstarZkEVM   Network = 3776
	//Mode         Network = 34443
	//Rootstock    Network = 30
	//Zora         Network = 7777777
	//Real         Network = 111188
)

var networkNames = map[Network]string{
	//Ethereum:   "Ethereum",
	//Optimism:   "Optimism",
	PolygonPoS: "Polygon PoS",
	//Base:       "Base",
	//Arbitrum:   "Arbitrum",
	//Gnosis:       "Gnosis",
	//Metis:        "Metis",
	//BSC:          "BSC",
	//Linea:        "Linea",
	//Avalanche:    "Avalanche",
	//Blast:        "Blast",
	//PolygonZkEVM: "Polygon zkEVM",
	//AstarZkEVM:   "Astar zkEVM",
	//Mode:         "Mode",
	//Rootstock:    "Rootstock",
	//Zora:         "Zora",
	//Real:         "Real",
}

func GetAllNetworks() []Network {
	return []Network{
		//Ethereum,
		//Optimism,
		PolygonPoS,
		//Base,
		//Arbitrum,
		//Gnosis,
		//Metis,
		//BSC,
		//Linea,
		//Avalanche,
		//Blast,
		//PolygonZkEVM,
		//AstarZkEVM,
		//Mode,
		//Rootstock,
		//Zora,
		//Real,
	}
}

func IsNetworkExpensive(network Network) bool {
	switch network {
	case Ethereum:
		return true
	default:
		return false
	}
}
