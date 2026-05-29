package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Definição das métricas obrigatórias (Parte 2)
var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Volume total de requisicoes recebidas.",
		},
		[]string{"path", "status"},
	)
	serviceUp = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "service_up",
			Help: "Disponibilidade do servico (1 para UP, 0 para DOWN).",
		},
	)
)

func init() {
	// Registra as métricas no coletor global do Prometheus
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(serviceUp)
	// Define o serviço como disponível
	serviceUp.Set(1)
}

type Response struct {
	Nome    string `json:"nome"`
	Horario string `json:"horario"`
}

func projetoKorpHandler(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	defer func() {
		// Incrementa o contador de requisições por rota e status
		httpRequestsTotal.WithLabelValues(r.URL.Path, http.StatusText(status)).Inc()
	}()

	if r.Method != http.MethodGet {
		status = http.StatusMethodNotAllowed
		http.Error(w, "Metodo nao permitido", status)
		return
	}

	res := Response{
		Nome:    "Projeto Korp",
		Horario: time.Now().UTC().Format(time.RFC3339), // Horário dinâmico em UTC
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(res)
}

func main() {
	mux := http.NewServeMux()
	
	// Endpoints
	mux.HandleFunc("/projeto-korp", projetoKorpHandler)
	mux.Handle("/metrics", promhttp.Handler()) // Endpoint de monitoramento

	log.Println("Servidor rodando na porta 8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}