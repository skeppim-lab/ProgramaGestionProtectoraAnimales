package main

// Pruebas de integración de extremo a extremo: compilan el programa, lo arrancan
// como en un ordenador real y lo usan por la red.

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var programa string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "protectora-prueba-")
	if err != nil {
		panic(err)
	}
	programa = filepath.Join(dir, "protectora-prueba.exe")
	if s, err := exec.Command("go", "build", "-o", programa, ".").CombinedOutput(); err != nil {
		fmt.Printf("no compila: %v\n%s", err, s)
		os.Exit(1)
	}
	n := m.Run()
	os.RemoveAll(dir)
	os.Exit(n)
}

// orden ejecuta el programa hasta que termina.
func orden(t *testing.T, args ...string) (string, error) {
	t.Helper()
	s, err := exec.Command(programa, args...).CombinedOutput()
	return string(s), err
}

type servidor struct {
	t      *testing.T
	base   string
	puerto string
	h      *http.Client
	parar  func()
}

func arranca(t *testing.T, datos string, args ...string) *servidor {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, puerto, _ := net.SplitHostPort(l.Addr().String())
	l.Close()
	var salida bytes.Buffer
	cmd := exec.Command(programa, append([]string{"-solo-local", "-puerto", puerto, "-datos", datos}, args...)...)
	cmd.Stdout, cmd.Stderr = &salida, &salida
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	parado := false
	s := &servidor{t: t, puerto: puerto, base: "http://127.0.0.1:" + puerto, parar: func() {
		if !parado { // corte en seco, como un apagón
			parado = true
			cmd.Process.Kill()
			cmd.Wait()
		}
	}}
	t.Cleanup(s.parar)
	if len(args) > 0 && args[0] == "-https" {
		s.base = "https://127.0.0.1:" + puerto
	}
	j, _ := cookiejar.New(nil)
	s.h = &http.Client{Jar: j, Timeout: 20 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}, // certificado propio
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for range 100 {
		if r, err := s.h.Get(s.base + "/entrar"); err == nil {
			r.Body.Close()
			return s
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.parar()
	t.Fatalf("el programa no ha arrancado:\n%s", salida.String())
	return nil
}

func (s *servidor) pagina(ruta string) (int, string) {
	s.t.Helper()
	r, err := s.h.Get(s.base + ruta)
	if err != nil {
		s.t.Fatal(err)
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	return r.StatusCode, string(b)
}

func (s *servidor) envia(ruta string, kv ...string) string {
	s.t.Helper()
	v := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	r, _ := http.NewRequest("POST", s.base+ruta, strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Parcial", "1")
	res, err := s.h.Do(r)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	var j map[string]string
	json.NewDecoder(res.Body).Decode(&j)
	if res.StatusCode != 200 {
		s.t.Fatalf("POST %s: %d %v", ruta, res.StatusCode, j)
	}
	return j["ir"]
}

const claveIT = "clave-de-integracion"

func (s *servidor) instala() {
	s.t.Helper()
	s.envia("/primer-uso", "entidad", "Refugio de prueba", "nombre", "Ada", "usuario", "ada", "clave", claveIT)
	s.envia("/entrar", "usuario", "ada", "clave", claveIT)
}

func (s *servidor) registra(nombre string) string {
	s.t.Helper()
	return s.envia("/animales/nuevo", "especie", "gato", "nombre", nombre, "sexo", "hembra", "tamano", "pequeno", "vacunacion", "desconocida", "esterilizado", "desconocido", "ingreso", time.Now().Format("2006-01-02"))
}

func TestInstalacionYCorteDeLuz(t *testing.T) {
	t.Parallel()
	datos := filepath.Join(t.TempDir(), "mis datos ñ")
	s := arranca(t, datos)
	if n, _ := s.pagina("/"); n != 303 {
		t.Errorf("sin entrar: %d", n)
	}
	s.instala()
	u := s.registra("Nina")
	s.parar() // sin cierre ordenado
	s = arranca(t, datos)
	s.envia("/entrar", "usuario", "ada", "clave", claveIT)
	if n, h := s.pagina(u); n != 200 || !strings.Contains(h, "Nina") {
		t.Errorf("tras el corte se ha perdido el animal: %d", n)
	}
	if n, _ := s.pagina("/primer-uso"); n != 422 {
		t.Errorf("el primer uso debe quedar cerrado: %d", n)
	}
}

func TestCopiarYRestaurarDesdeLaConsola(t *testing.T) {
	t.Parallel()
	raiz := t.TempDir()
	datos, copias := filepath.Join(raiz, "datos"), filepath.Join(raiz, "copias")
	os.Mkdir(copias, 0o700)
	s := arranca(t, datos)
	s.instala()
	s.envia("/ajustes", "nombre", "Refugio de prueba", "minutos_inactividad", "30", "dias_observacion", "21", "dias_contactos", "21", "dias_reflexion", "7", "dias_censo", "30", "copia_hora", "20:00", "copia_conservar", "5", "copia_destino", copias)
	s.registra("Antes")
	s.envia("/copias")
	var l []string
	for range 100 { // la copia se hace aparte
		if l, _ = filepath.Glob(filepath.Join(copias, "protectora-*.zip")); len(l) == 1 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(l) != 1 {
		t.Fatalf("no hay copia: %v", l)
	}
	s.registra("Despues")
	s.parar()

	mala := filepath.Join(raiz, "mala.zip")
	os.WriteFile(mala, []byte("esto no es un zip"), 0o600)
	if sal, err := orden(t, "-datos", datos, "restaurar", mala); err == nil || !strings.Contains(sal, "no se ha cambiado nada") {
		t.Errorf("copia dañada aceptada: %s", sal)
	}
	if sal, err := orden(t, "-datos", datos, "restaurar", l[0]); err != nil {
		t.Fatalf("restaurar: %v\n%s", err, sal)
	}
	if p, _ := filepath.Glob(datos + "-previo-*"); len(p) != 1 {
		t.Errorf("los datos anteriores deben conservarse: %v", p)
	}
	s = arranca(t, datos)
	s.envia("/entrar", "usuario", "ada", "clave", claveIT)
	if _, h := s.pagina("/animales"); !strings.Contains(h, "Antes") || strings.Contains(h, "Despues") {
		t.Error("los datos no son los de la copia")
	}
}

func TestHTTPS(t *testing.T) {
	t.Parallel()
	s := arranca(t, t.TempDir(), "-https")
	s.instala()
	r, err := s.h.PostForm(s.base+"/entrar", url.Values{"usuario": {"ada"}, "clave": {claveIT}})
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if c := r.Cookies(); len(c) != 1 || !c[0].Secure || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode {
		t.Errorf("la sesión no va protegida: %v", c)
	}
	if c := r.TLS.PeerCertificates[0]; c.VerifyHostname("localhost") != nil || c.NotAfter.Before(time.Now().AddDate(1, 0, 0)) {
		t.Errorf("certificado: %v %v", c.DNSNames, c.NotAfter)
	}
}

func TestPuertoOcupadoYSoloLocal(t *testing.T) {
	t.Parallel()
	s := arranca(t, t.TempDir())
	if sal, err := orden(t, "-solo-local", "-puerto", s.puerto, "-datos", t.TempDir()); err == nil || !strings.Contains(sal, "no está libre") {
		t.Errorf("segunda copia en el mismo puerto: %s", sal)
	}
	ds, _ := net.InterfaceAddrs()
	for _, d := range ds {
		if ip, ok := d.(*net.IPNet); ok && ip.IP.To4() != nil && !ip.IP.IsLoopback() {
			if c, err := net.DialTimeout("tcp", net.JoinHostPort(ip.IP.String(), s.puerto), time.Second); err == nil {
				c.Close()
				t.Error("con -solo-local responde también desde la red")
			}
		}
	}
}

func TestDatosDeEjemplo(t *testing.T) {
	t.Parallel()
	datos := filepath.Join(t.TempDir(), "ejemplo")
	sal, err := orden(t, "-datos", datos, "demo")
	m := regexp.MustCompile(`: (\w+)\s*$`).FindStringSubmatch(sal)
	if err != nil || m == nil {
		t.Fatalf("%v %s", err, sal)
	}
	if sal, err := orden(t, "-datos", datos, "demo"); err == nil || !strings.Contains(sal, "no está vacía") {
		t.Errorf("ha escrito sobre datos existentes: %s", sal)
	}
	s := arranca(t, datos)
	for _, u := range []string{"cuidador", "admin"} {
		s.envia("/entrar", "usuario", u, "clave", m[1])
		if n, h := s.pagina("/animales"); n != 200 || !strings.Contains(h, "Milo") {
			t.Errorf("%s no ve los animales: %d", u, n)
		}
	}
}

func TestOrdenDesconocida(t *testing.T) {
	t.Parallel()
	datos := filepath.Join(t.TempDir(), "x")
	if sal, err := orden(t, "-datos", datos, "borrar"); err == nil || !strings.Contains(sal, "orden no reconocida") {
		t.Errorf("%s", sal)
	}
	if _, err := os.Stat(datos); err == nil {
		t.Error("una orden errónea no debe crear datos")
	}
}
