// In thời điểm của các khối đánh dấu nâng cấp trên mạng chính.
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/params"
)

func main() {
	client, err := ethclient.Dial(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	c := params.MainnetChainConfig
	byBlock := []struct {
		name   string
		number *big.Int
	}{
		{"Homestead", c.HomesteadBlock}, {"DAO", c.DAOForkBlock},
		{"Tangerine Whistle", c.EIP150Block}, {"Spurious Dragon", c.EIP158Block},
		{"Byzantium", c.ByzantiumBlock}, {"Constantinople", c.ConstantinopleBlock},
		{"Istanbul", c.IstanbulBlock}, {"Muir Glacier", c.MuirGlacierBlock},
		{"Berlin", c.BerlinBlock}, {"London", c.LondonBlock},
		{"Arrow Glacier", c.ArrowGlacierBlock}, {"Gray Glacier", c.GrayGlacierBlock},
		{"khối 1", big.NewInt(1)}, {"khối PoW cuối", big.NewInt(15537393)},
		{"khối PoS đầu", big.NewInt(15537394)},
	}
	for _, f := range byBlock {
		h, err := client.HeaderByNumber(context.Background(), f.number)
		if err != nil {
			log.Fatal(f.name, ": ", err)
		}
		fmt.Printf("%-18s %9d  %s  difficulty=%v\n", f.name, f.number,
			time.Unix(int64(h.Time), 0).UTC().Format("02/01/2006 15:04:05"), h.Difficulty)
	}
	for _, f := range []struct {
		name string
		t    *uint64
	}{{"Shanghai", c.ShanghaiTime}, {"Cancun", c.CancunTime}, {"Prague", c.PragueTime},
		{"Osaka", c.OsakaTime}, {"BPO1", c.BPO1Time}, {"BPO2", c.BPO2Time}} {
		fmt.Printf("%-18s %9s  %s\n", f.name, "-", time.Unix(int64(*f.t), 0).UTC().Format("02/01/2006 15:04:05"))
	}
}
