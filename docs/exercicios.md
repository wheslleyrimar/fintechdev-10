# Exercícios — Aula 10: FinOps e Sustentabilidade em Cloud

Use estes exercícios para praticar após subir o laboratório e ler [conceitos.md](conceitos.md).

---

## 1. Testar a aplicação

### 1.1 Subir o ambiente

```bash
docker compose up --build -d
```

Aguarde todos os containers estarem rodando. Verifique com `docker compose ps`.

### 1.2 Health dos serviços

Confirme que cada serviço está saudável:

```bash
curl http://localhost:8080/health   # payment
curl http://localhost:8081/health   # antifraud
curl http://localhost:8082/health   # ledger
```

Resposta esperada de cada um: `{"status":"healthy"}`.

### 1.3 Fluxo de pagamento (fan-out)

Um request no payment dispara duas chamadas internas:

```bash
curl http://localhost:8080/payments
```

Resposta esperada: JSON com `paymentId`, `status`, `durationMs`, `processedAt`.  
Se `status` for `success`, antifraud e ledger responderam OK.

### 1.4 Métricas por serviço

Abra o Prometheus: **http://localhost:9090**

- **Explore** → query: `rate(http_requests_total[5m])`
- Execute algumas vezes: `curl http://localhost:8080/payments` (ex.: 5 vezes)
- Rode a query de novo e compare os valores por `job` (payment-service, antifraud-service, ledger-service).

**Pergunta:** Para cada request em `/payments`, quantos requests aparecem no total nos três serviços? (Resposta esperada: 1 + 1 + 1 = 3.)

### 1.5 Parar o ambiente

```bash
docker compose down
```

---

## 2. Exercícios de reflexão (FinOps)

Responda com base nos conceitos da aula e no comportamento do lab.

### 2.1 Custo e arquitetura

- **2.1.1** No lab, 1 request do cliente vira 3 no backend. Cite duas formas de reduzir esse “custo por transação” sem mudar a regra de negócio (antifraud + ledger).
- **2.1.2** Se o frontend chamasse antifraud e ledger **diretamente** (sem o payment no meio), o que aconteceria com: (a) número de requests na rede do cliente; (b) retries em caso de falha?

### 2.2 Anti-patterns

- **2.2.1** “Fan-out distribuído explode custo silenciosamente.” Explique com um exemplo: uma tela que chama 5 APIs diferentes. O que acontece com custo de compute e rede?
- **2.2.2** Por que “trazer todos os dados e filtrar no cliente” tende a aumentar custo? Pense em rede, payload e tempo de resposta.

### 2.3 Cache e dado

- **2.3.1** No fluxo payment → antifraud e ledger, onde um **cache** faria sentido? Onde **não** faria? Justifique em uma linha para cada caso.
- **2.3.2** “Dado velho custa dinheiro.” Liste três consequências de manter dados transacionais sem política de arquivamento ou exclusão (pense em storage, índice, backup).

### 2.4 Banco e data lake

- **2.4.1** Por que usar um **banco transacional** como “data lake” (relatórios pesados, histórico infinito) costuma aumentar custo e risco?
- **2.4.2** Que tipo de armazenamento ou pipeline você usaria para analytics e histórico, mantendo o transacional só para transações?

### 2.5 Controle em produção

- **2.5.1** Além de “ligar/desligar feature”, cite dois usos de **toggle** que impactam custo ou estabilidade em produção.
- **2.5.2** Auto-scale “mal configurado” pode aumentar a fatura. Cite duas configurações erradas comuns e o que fazer para corrigir.

---

## 3. Exercício prático opcional (Prometheus)

Com o ambiente rodando:

1. Gere carga: em um terminal, rode várias vezes (ou use um loop):
   ```bash
   for i in $(seq 1 20); do curl -s http://localhost:8080/payments > /dev/null; done
   ```
2. No Prometheus, use:
   - `sum by (job) (increase(http_requests_total[2m]))`
3. Interprete: você deve ver aproximadamente 20 requests no payment e 20 em antifraud e 20 em ledger (um request do usuário = 3 no sistema).

---

## Respostas sugeridas (guia do professor)

- **2.1.1** Ex.: introduzir BFF que agrega em uma chamada; cache onde o resultado pode ser reutilizado (ex.: mesma análise de risco em X segundos).
- **2.1.2** (a) Mais round-trips do cliente; (b) cada cliente pode fazer retry → mesma falha gera N vezes mais carga.
- **2.2.1** 1 tela = 5 requests; com 1000 usuários = 5000 requests; cada um pode ter retry, timeout, payload grande → custo de compute e rede sobe.
- **2.2.2** Mais bytes na rede, mais tempo de resposta, mais consumo no backend para serializar e enviar.
- **2.3.1** Cache pode fazer sentido para leituras repetidas (ex.: resultado de antifraud para o mesmo contexto em X segundos). Não faz sentido para escrita no ledger (consistência).
- **2.3.2** Ex.: storage cresce sem limite; índices maiores e mais caros; backups e réplicas maiores e mais lentos.
- **2.4.1** Queries pesadas competem com transações, aumentam IOPS e latência; modelo de cobrança de OLTP é caro para volume de analytics.
- **2.4.2** Data lake, warehouse ou pipeline que exporta para armazenamento/analytics com lifecycle e modelo de custo adequado.
- **2.5.1** Ex.: rollout gradual (controlar % de tráfego/custo); kill switch para desligar integração ou caminho caro.
- **2.5.2** Ex.: escalar por métrica errada (CPU quando o gargalo é I/O); mínimo alto desnecessário ou sem limite máximo (risco de explodir instâncias).
