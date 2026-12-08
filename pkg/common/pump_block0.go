package common

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// PumpBlock0Fee is caller-maintained Global state and intended execution slot.
// Also supply the curve creation slot and immutable exempt creator. Missing context
// or a zero creation slot retains legacy zero tax, not proof of exemption.
type PumpBlock0Fee struct {
	Block0TaxBps uint64
	CurrentSlot  uint64
}

func DecodePumpBlock0Fee(data []byte, slot uint64) (*PumpBlock0Fee, error) {
	if len(data) < 1096 || (len(data) > 1096 && len(data) < 1104) || !bytes.Equal(data[:8], []byte{167, 232, 232, 177, 200, 108, 114, 127}) {
		return nil, fmt.Errorf("invalid Pump Global")
	}
	var bps uint64
	if len(data) >= 1104 {
		bps = binary.LittleEndian.Uint64(data[1096:1104])
	}
	return &PumpBlock0Fee{bps, slot}, nil
}
func (f *PumpBlock0Fee) EffectiveBps(created uint64, exempt, user [32]byte) uint64 {
	if f != nil && created != 0 && f.CurrentSlot <= created && exempt != user {
		return f.Block0TaxBps
	}
	return 0
}
