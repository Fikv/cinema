package pki

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

type CA struct {
	Cert *x509.Certificate
	Key  *rsa.PrivateKey
	PEM  []byte 
}

type MovieIssuer struct {
	Cert *x509.Certificate
	Key  *rsa.PrivateKey
	PEM  []byte 
}

type Manager struct {
	mu      sync.RWMutex
	ca      CA
	movies  map[int64]*MovieIssuer 
	charPEM map[int64][]byte       
}

func NewManager(caCertPEM, caKeyPEM []byte) (*Manager, error) {
	cert, key, err := parseRSACertKey(caCertPEM, caKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("parse CA: %w", err)
	}
	return &Manager{
		ca:      CA{Cert: cert, Key: key, PEM: caCertPEM},
		movies:  make(map[int64]*MovieIssuer),
		charPEM: make(map[int64][]byte),
	}, nil
}

func (m *Manager) EnsureMovieCert(movieID int64, commonName string) ([]byte, error) {
	m.mu.RLock()
	if iss, ok := m.movies[movieID]; ok {
		m.mu.RUnlock()
		return iss.PEM, nil
	}
	m.mu.RUnlock()

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("rsa key gen: %w", err)
	}

	tmpl := baseTemplate(commonName, true)
	tmpl.IsCA = true
	tmpl.BasicConstraintsValid = true
	tmpl.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature

	der, err := x509.CreateCertificate(rand.Reader, tmpl, m.ca.Cert, &priv.PublicKey, m.ca.Key)
	if err != nil {
		return nil, fmt.Errorf("create movie cert: %w", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parse movie cert: %w", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})

	issuer := &MovieIssuer{Cert: cert, Key: priv, PEM: pemBytes}

	m.mu.Lock()
	m.movies[movieID] = issuer
	m.mu.Unlock()

	return pemBytes, nil
}

func (m *Manager) EnsureCharacterCert(charID, movieID int64, commonName string) ([]byte, error) {
	m.mu.RLock()
	if pem, ok := m.charPEM[charID]; ok {
		m.mu.RUnlock()
		return pem, nil
	}
	m.mu.RUnlock()

	m.mu.RLock()
	iss, ok := m.movies[movieID]
	m.mu.RUnlock()
	if !ok {
		if _, err := m.EnsureMovieCert(movieID, fmt.Sprintf("movie-%d", movieID)); err != nil {
			return nil, err
		}
		m.mu.RLock()
		iss = m.movies[movieID]
		m.mu.RUnlock()
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("rsa key gen: %w", err)
	}

	tmpl := baseTemplate(commonName, false /*leaf*/)
	tmpl.IsCA = false
	tmpl.BasicConstraintsValid = true
	tmpl.KeyUsage = x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
	tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, iss.Cert, &priv.PublicKey, iss.Key)
	if err != nil {
		return nil, fmt.Errorf("create character cert: %w", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})

	m.mu.Lock()
	m.charPEM[charID] = pemBytes
	m.mu.Unlock()

	return pemBytes, nil
}

func parseRSACertKey(certPEM, keyPEM []byte) (*x509.Certificate, *rsa.PrivateKey, error) {
	// cert
	cb, _ := pem.Decode(certPEM)
	if cb == nil || cb.Type != "CERTIFICATE" {
		return nil, nil, fmt.Errorf("bad cert pem")
	}
	cert, err := x509.ParseCertificate(cb.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse cert: %w", err)
	}

	kb, _ := pem.Decode(keyPEM)
	if kb == nil {
		return nil, nil, fmt.Errorf("bad key pem")
	}
	var key *rsa.PrivateKey

	switch kb.Type {
	case "RSA PRIVATE KEY":
		key, err = x509.ParsePKCS1PrivateKey(kb.Bytes)
		if err != nil {
			return nil, nil, fmt.Errorf("parse pkcs1: %w", err)
		}
	case "PRIVATE KEY":
		any, err2 := x509.ParsePKCS8PrivateKey(kb.Bytes)
		if err2 != nil {
			return nil, nil, fmt.Errorf("parse pkcs8: %w", err2)
		}
		rk, ok := any.(*rsa.PrivateKey)
		if !ok {
			return nil, nil, fmt.Errorf("pkcs8 is not rsa key")
		}
		key = rk
	default:
		return nil, nil, fmt.Errorf("unsupported key type: %s", kb.Type)
	}

	return cert, key, nil
}

func baseTemplate(cn string, isCA bool) *x509.Certificate {
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	return &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   strings.TrimSpace(cn),
			Organization: []string{"Cinema"},
		},
		NotBefore: time.Now().Add(-time.Hour),
		NotAfter:  time.Now().Add(365 * 24 * time.Hour),

		IsCA:                  isCA,
		BasicConstraintsValid: true,
		MaxPathLenZero:        false,
	}
}
