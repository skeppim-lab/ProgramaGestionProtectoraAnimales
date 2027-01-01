package app

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// Certificado devuelve las rutas de un certificado propio, creándolo la primera
// vez. Vale para el nombre del equipo y sus direcciones actuales.
func Certificado(dir string) (cert, clave string, err error) {
	cert, clave = filepath.Join(dir, "certificado.pem"), filepath.Join(dir, "certificado-clave.pem")
	if _, err := os.Stat(cert); err == nil {
		return cert, clave, nil
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return
	}
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return
	}
	equipo, _ := os.Hostname()
	t := x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: "Protectora " + equipo}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(2, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true,
		DNSNames: []string{"localhost", equipo}, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}}
	if ds, err := net.InterfaceAddrs(); err == nil {
		for _, d := range ds {
			if ip, ok := d.(*net.IPNet); ok && ip.IP.IsPrivate() {
				t.IPAddresses = append(t.IPAddresses, ip.IP)
			}
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, &t, &t, &k.PublicKey, k)
	if err != nil {
		return
	}
	kb, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return
	}
	if err = os.WriteFile(clave, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kb}), 0o600); err != nil {
		return
	}
	err = os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	return
}
