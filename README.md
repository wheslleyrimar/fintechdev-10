# Aula 10 — FinOps e Sustentabilidade em Cloud

> **Custo é um sintoma. Arquitetura é a causa.**

## Objetivo

Fazer o aluno entender que **custo em cloud reflete decisões arquiteturais**, não apenas “quanto se consome”. Reduzir custo sem mudar arquitetura é paliativo; sustentabilidade vem do desenho.

- **Custo revela** como o sistema foi desenhado
- **Performance, confiabilidade e custo** estão ligados
- **BFF** não é só front-end — é controle de tráfego e custo
- **Anti-patterns** (frontend chamando N serviços, fan-out, retries) explodem custo em silêncio
- **Dado velho**, banco transacional usado como data lake e **auto-scale mal configurado** custam caro

## Arquitetura do laboratório

```
Client
  → payment-service (orquestrador / BFF)
        → antifraud-service
        → ledger-service
```

- **Fan-out**: um request no payment gera **2 chamadas** (antifraud + ledger) → 3x compute, 3x rede por transação.
- **Custo por request**: não é só o payment; é a soma de todos os hops.
- **Métricas**: observabilidade expõe “quem consome” e permite conectar uso à arquitetura.

## Como executar

### Pré-requisitos

- Docker e Docker Compose
- Portas livres: 8080, 8081, 8082, 9090

### Subir o ambiente

```bash
docker compose up --build
```

### Teste simples

```bash
curl http://localhost:8080/payments
```

Cada chamada dispara 2 chamadas internas. No Prometheus, veja o custo em termos de **requests totais** por serviço.

### Prometheus (custo como sintoma)

- URL: **http://localhost:9090**
- Queries úteis:
  - Total de requests por serviço: `rate(http_requests_total[5m])`
  - Comparar payment vs antifraud vs ledger: cada request em `/payments` gera 1 + 2 requests no sistema.

*“Um request do usuário vira três no backend. Custo triplica por decisão de arquitetura.”*

## Endpoints

| Serviço   | Porta | Endpoints                          |
|----------|-------|------------------------------------|
| payment  | 8080  | `GET/POST /payments`, `/health`, `/metrics` |
| antifraud| 8081  | `POST /check`, `/health`, `/metrics`        |
| ledger   | 8082  | `POST /entries`, `/health`, `/metrics`      |

## O que este laboratório demonstra

- **Custo por transação**: 1 request → N chamadas internas.
- **Fan-out e custo**: mais serviços no caminho = mais compute e rede.
- **Observabilidade**: métricas permitem atribuir custo a cada camada e discutir onde um BFF ou cache faria diferença.

## Como testar a aplicação

1. **Subir:** `docker compose up --build -d`
2. **Health:** `curl http://localhost:8080/health` (e 8081, 8082 para antifraud e ledger)
3. **Pagamento:** `curl http://localhost:8080/payments` — cada chamada gera 2 chamadas internas (antifraud + ledger)
4. **Métricas:** abra http://localhost:9090 e use a query `rate(http_requests_total[5m])` para ver requests por serviço
5. **Parar:** `docker compose down`

Guia passo a passo: [QUICKSTART.md](QUICKSTART.md). **Exercícios:** [docs/exercicios.md](docs/exercicios.md).

## Documentação

- **Roteiro para o professor**: [docs/roteiro-aula.md](docs/roteiro-aula.md)
- **Conceitos técnicos**: [docs/conceitos.md](docs/conceitos.md)
- **Exercícios**: [docs/exercicios.md](docs/exercicios.md)
- **Quickstart**: [QUICKSTART.md](QUICKSTART.md)

## Conexão com outras aulas

- **Aula 8**: SRE — custo de indisponibilidade e error budget.
- **Aula 9**: Performance — latência e fan-out que viram custo (retries, tempo de CPU).
- **Aula 10**: FinOps — custo como reflexo da arquitetura; sustentabilidade exige desenho certo.

---

*“Corte custo na arquitetura, não só no dashboard.”*
