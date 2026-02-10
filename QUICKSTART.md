# Quickstart — Aula 10

## 1. Subir o ambiente

```bash
docker compose up --build
```

Aguarde todos os serviços estarem saudáveis (payment, antifraud, ledger, prometheus).

## 2. Teste simples

```bash
curl http://localhost:8080/payments
```

Resposta esperada: JSON com `paymentId`, `status`, `durationMs`, `processedAt`.  
Cada chamada gera internamente 2 chamadas (antifraud + ledger) — 1 request do usuário vira 3 no backend.

## 3. Prometheus (custo como sintoma)

1. Abra **http://localhost:9090**
2. Aba **Graph** (ou **Explore**).
3. Exemplos de queries:
   - Requests por serviço (taxa):  
     `rate(http_requests_total[5m])`
   - Total de requests por job:  
     `sum by (job) (rate(http_requests_total[5m]))`

Interprete: para cada request em `/payments`, o sistema processa 1 no payment, 1 no antifraud e 1 no ledger. Custo de compute e rede é triplicado por essa decisão de arquitetura.

## 4. Parar

```bash
docker compose down
```

---

**Próximos passos:**  
- **Exercícios** (testes + reflexão + Prometheus): [docs/exercicios.md](docs/exercicios.md)  
- Roteiro da aula: [docs/roteiro-aula.md](docs/roteiro-aula.md)  
- Conceitos: [docs/conceitos.md](docs/conceitos.md)
