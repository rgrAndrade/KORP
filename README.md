

readme_content = """# Desafio DevOps - Server HTTP em Go com Proxy Reverso e Observabilidade

Este repositório contém a solução completa para o desafio técnico de provisionamento, automação e monitoramento de uma aplicação web. O projeto foi desenhado sob a perspectiva de práticas modernas de Engenharia DevOps, eliminando processos manuais através da infraestrutura como código (IaC) e garantindo observabilidade total do ambiente.

---

## 🚀 Visão Geral da Arquitetura

A solução é composta por uma arquitetura multi-container totalmente orquestrada de forma automatizada:

1. **Aplicação Core (Go):** Um servidor HTTP de alta performance rodando em Go 1.23, expondo endpoints de aplicação e métricas nativas para o Prometheus.
2. **Proxy Reverso (NGINX):** Atua como a única porta de entrada do ambiente (Porta `80`), encapsulando a aplicação Go e gerenciando o tráfego de forma segura.
3. **Coleta de Métricas (Prometheus):** Realiza o *scraping* ativo dos dados e métricas de saúde da aplicação Go através de uma rede interna isolada.
4. **Visualização de Dados (Grafana):** Painel gráfico integrado que consome os dados do Prometheus, configurado com provisionamento automático (DataSource e Dashboards como código).
5. **Orquestrador de Infraestrutura (Ansible):** Ferramenta de automação que prepara o ambiente local, valida os arquivos, gerencia o ciclo de vida do Docker e valida o funcionamento da aplicação através de testes automatizados de fumaça (*smoke tests*).

---

## 🛠️ Tecnologias Utilizadas

* **Linguagem:** Go 1.23 (Engine de Alta Performance)
* **Containerização:** Docker & Docker Compose
* **Automação & Configuração:** Ansible
* **Proxy & Web Server:** NGINX
* **Monitoramento & Observabilidade:** Prometheus & Grafana
* **Ambiente de Desenvolvimento:** WSL2 (Ubuntu)

---

## 📂 Estrutura do Projeto
