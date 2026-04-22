package ct

import (
	"encoding/base64"
	"fmt"
	"time"

	ctgo "github.com/google/certificate-transparency-go"
	ctx509 "github.com/google/certificate-transparency-go/x509"
)

// ParsedEntry is the subset of certificate data the matcher needs.
type ParsedEntry struct {
	LogIndex   int64
	CommonName string
	DNSNames   []string
	Issuer     string
	NotBefore  time.Time
	NotAfter   time.Time
	IsPrecert  bool
}

// ParseEntry decodes a raw CT log entry (base64 leaf_input + extra_data) and
// extracts CN / DNS SANs / issuer / validity. Pre-certificates are handled as
// well as regular X.509 entries.
func ParseEntry(index int64, raw RawLogEntry) (*ParsedEntry, error) {
	leafInput, err := base64.StdEncoding.DecodeString(raw.LeafInput)
	if err != nil {
		return nil, fmt.Errorf("decode leaf_input: %w", err)
	}
	extraData, err := base64.StdEncoding.DecodeString(raw.ExtraData)
	if err != nil {
		return nil, fmt.Errorf("decode extra_data: %w", err)
	}

	leaf := &ctgo.LeafEntry{LeafInput: leafInput, ExtraData: extraData}
	entry, err := ctgo.LogEntryFromLeaf(index, leaf)
	if err != nil && entry == nil {
		return nil, fmt.Errorf("parse leaf: %w", err)
	}

	cert, isPrecert := pickCertificate(entry)
	if cert == nil {
		return nil, fmt.Errorf("no parsable certificate in entry")
	}

	return &ParsedEntry{
		LogIndex:   index,
		CommonName: cert.Subject.CommonName,
		DNSNames:   dedupStrings(cert.DNSNames),
		Issuer:     cert.Issuer.String(),
		NotBefore:  cert.NotBefore,
		NotAfter:   cert.NotAfter,
		IsPrecert:  isPrecert,
	}, nil
}

func pickCertificate(entry *ctgo.LogEntry) (*ctx509.Certificate, bool) {
	if entry == nil {
		return nil, false
	}
	if entry.X509Cert != nil {
		return entry.X509Cert, false
	}
	if entry.Precert != nil && entry.Precert.TBSCertificate != nil {
		return entry.Precert.TBSCertificate, true
	}
	return nil, false
}

func dedupStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
