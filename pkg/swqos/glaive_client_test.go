package swqos

import (
	"testing"

	soltradesdk "github.com/0xfnzero/sol-trade-sdk-golang/v11/pkg"
)

func TestCreateGlaiveClient(t *testing.T) {
	httpTransport := soltradesdk.SwqosTransportHTTP
	factory := &ClientFactory{}

	glaive, err := factory.CreateClient(soltradesdk.SwqosConfig{
		Type:          soltradesdk.SwqosTypeGlaive,
		Region:        soltradesdk.SwqosRegionDefault,
		APIKey:        "550e8400-e29b-41d4-a716-446655440000",
		Transport:     &httpTransport,
		MEVProtection: false,
	}, "http://localhost:8899")
	if err != nil {
		t.Fatal(err)
	}
	if glaive.GetSwqosType() != soltradesdk.SwqosTypeGlaive {
		t.Fatalf("glaive type: %v", glaive.GetSwqosType())
	}
	if glaive.MinTipSol() != MinTipGlaive {
		t.Fatalf("glaive tip: %v", glaive.MinTipSol())
	}
}
