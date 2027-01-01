// Protectora: gestión local de una protectora de perros y gatos.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"protectora/internal/app"
)

func main() {
	puerto := flag.Int("puerto", 8080, "puerto de la red local")
	datos := flag.String("datos", "datos", "carpeta de datos")
	https := flag.Bool("https", false, "servir por HTTPS con un certificado propio")
	soloLocal := flag.Bool("solo-local", false, "aceptar conexiones solo desde este ordenador")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), `Uso:
  protectora [opciones]                      arranca la aplicación
  protectora [opciones] restaurar COPIA.zip  recupera una copia (con la aplicación parada)
  protectora [opciones] demo                 crea datos de ejemplo en una carpeta vacía
Opciones:`)
		flag.PrintDefaults()
	}
	flag.Parse()
	if err := ejecutar(*puerto, *datos, *https, *soloLocal, flag.Args()); err != nil {
		log.Println("ERROR:", err)
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func ejecutar(puerto int, datos string, https, soloLocal bool, args []string) error {
	dir, err := filepath.Abs(datos)
	if err != nil {
		return err
	}
	host := ""
	if soloLocal {
		host = "127.0.0.1"
	}
	dirEscucha := net.JoinHostPort(host, fmt.Sprint(puerto))
	if len(args) > 0 {
		switch {
		case args[0] == "restaurar" && len(args) == 2:
			previo, err := app.Restaurar(args[1], dir)
			if err != nil {
				return err
			}
			fmt.Println("Copia restaurada y verificada en", dir)
			if previo != "" {
				fmt.Println("Los datos anteriores se conservan en", previo)
			}
			return nil
		case args[0] == "demo" && len(args) == 1:
			clave, err := app.Demo(dir)
			if err != nil {
				return err
			}
			fmt.Printf("Datos de ejemplo creados en %s\nUsuarios: admin y cuidador. Contraseña de ambos: %s\n", dir, clave)
			return nil
		}
		flag.Usage()
		return errors.New("orden no reconocida")
	}

	// El puerto se reserva antes de abrir los datos: impide dos servidores a la vez.
	l, err := net.Listen("tcp", dirEscucha)
	if err != nil {
		return fmt.Errorf("el puerto %d no está libre (¿ya está abierta la aplicación?): %w", puerto, err)
	}
	defer l.Close()
	a, err := app.Nueva(dir, https)
	if err != nil {
		return err
	}
	defer a.Cerrar()
	registro, err := os.OpenFile(filepath.Join(dir, "servidor.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer registro.Close()
	log.SetOutput(io.MultiWriter(registro, os.Stderr))

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	go a.ProgramarCopias(ctx)
	s := &http.Server{Handler: a.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 5 * time.Minute, IdleTimeout: 2 * time.Minute}
	go func() {
		<-ctx.Done()
		c, fin := context.WithTimeout(context.Background(), 10*time.Second)
		defer fin()
		s.Shutdown(c)
	}()
	esquema := "http"
	if https {
		esquema = "https"
		cert, clave, err := app.Certificado(dir)
		if err != nil {
			return err
		}
		log.Printf("Aplicación en marcha: %s://localhost:%d", esquema, puerto)
		err = s.ServeTLS(l, cert, clave)
		return sinCierre(err)
	}
	log.Printf("Aplicación en marcha: %s://localhost:%d", esquema, puerto)
	return sinCierre(s.Serve(l))
}

func sinCierre(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
