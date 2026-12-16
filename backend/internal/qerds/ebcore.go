package qerds

import (
	"fmt"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/euid"
)

// ebcorePrefix starts an ebcore party id in the short form WE BUILD's CS-15
// uses, ebcore:iso6523:<ICD>:<id>: the company's number in the register that
// the ISO 6523 code names (0106 for the KVK Handelsregister).
const ebcorePrefix = "ebcore:iso6523:"

// EbcoreAddress is the digital address of the company e identifies: its number
// in its register, e.g. ebcore:iso6523:0106:12345678 for a KVK number. A
// register without an ISO 6523 code has none (euid.ErrNoICD).
func EbcoreAddress(e euid.EUID) (string, error) {
	party, err := e.ISO6523()
	if err != nil {
		return "", fmt.Errorf("qerds: ebcore address: %w", err)
	}
	return ebcorePrefix + party.String(), nil
}
