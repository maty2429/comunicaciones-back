package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"comunicaciones/internal/platform/config"
	"comunicaciones/internal/platform/database"
	"comunicaciones/internal/platform/server"
)

const (
	reset = "\033[0m"
	bold  = "\033[1m"
	cyan  = "\033[36m"
	gray  = "\033[90m"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL no está configurada")
	}

	// 1. Validar puerto ocupado antes de inicializar nada más
	listener, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("Error al iniciar el servidor en el puerto %s: %v. (Asegúrate de que el puerto no esté en uso)", cfg.Port, err)
	}
	defer listener.Close()

	// 2. Conectar a la base de datos
	pool := database.MustConnect(cfg.DatabaseURL)
	defer pool.Close()

	// 3. Inicializar servidor
	srv := server.New(pool)

	// 4. Mostrar log de inicio limpio
	fmt.Printf("%s[INFO]%s Servidor listo en %shttp://localhost:%s%s\n\n", cyan, reset, bold, cfg.Port, reset)

	// 5. Servir usando el listener activo
	log.Fatal(http.Serve(listener, srv))
}
