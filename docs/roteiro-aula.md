# Roteiro da Aula 10 — FinOps e Sustentabilidade em Cloud

## Tema central

**Custo é um sintoma. Arquitetura é a causa.**

## Como conduzir a prática em aula

### 1. Subir o ambiente

```bash
docker compose up --build
```

### 2. Teste simples

```bash
curl http://localhost:8080/payments
```

**O que explicar:**

- Um único request do usuário.
- Nos bastidores: o payment chama antifraud e ledger (fan-out).
- **1 request do cliente = 3 requests no sistema** (payment + antifraud + ledger).

### 3. Prometheus: custo como sintoma

- Acesse: **http://localhost:9090**
- Mostre:
  - `rate(http_requests_total[5m])` — compare quantidade de requests por serviço.
  - Para cada request em `/payments`, esperamos 1 no payment, 1 no antifraud, 1 no ledger.

**Frase para usar:**  
*“Cada linha da fatura tem uma causa. Aqui, a causa é: um request vira três.”*

### 4. Discussão guiada (parte mais importante)

**Custo e arquitetura:**

- Onde o custo de compute aparece nesse desenho?
- Se o frontend chamasse antifraud e ledger direto (sem BFF), o que mudaria em número de requests e rede?
- Onde um cache faria sentido? Onde não faria?

**Anti-patterns:**

- O que acontece com retries se cada cliente (ou cada serviço) fizer seu próprio retry?
- Por que “dado não filtrado” (trazer tudo e filtrar no cliente) custa caro?
- Fan-out distribuído: 1 tela com 10 chamadas diretas do front — quem paga a conta?

**Dado e storage:**

- Por que “dado velho” custa? (storage, índice, backup, réplica.)
- Por que banco transacional não deve ser data lake?

**Controle:**

- Para que serve um toggle nesse contexto? (rollout, kill switch, desligar caminho caro.)
- O que pode dar errado com auto-scale mal configurado?

**Conclusão:**  
*“Custo não se resolve só cortando recurso. Resolve-se desenhando certo.”*

---

## O que o laboratório ensina implicitamente

- Custo por transação = soma do que cada camada consome.
- Fan-out multiplica compute e rede.
- Observabilidade permite atribuir custo a cada parte do sistema.
- BFF e cache são decisões que afetam a fatura.
- Performance e confiabilidade mal resolvidas viram custo (retries, overload).

## Checklist técnico do professor

Durante a aula, validar:

- [ ] O aluno associa custo a decisões de arquitetura (não só a “uso”)?
- [ ] O aluno entende o papel do BFF além do “front-end”?
- [ ] O aluno identifica anti-patterns (N chamadas do front, retries duplicados, fan-out)?
- [ ] O aluno relaciona “dado velho” e “banco transacional como data lake” a custo?
- [ ] O aluno vê toggle e auto-scale como ferramentas que impactam custo?

## Resultado esperado (nível sênior)

O aluno deve:

- Interpretar custo como reflexo da arquitetura.
- Pensar em Performance, Confiabilidade e Custo juntos.
- Saber onde BFF, cache e lifecycle de dados entram no desenho.
- Desconfiar de “reduzir custo” sem mudar desenho.

**Se ele sair dizendo:** *“Custo é sintoma; a causa está no desenho do sistema.”*  
→ A Aula 10 cumpriu seu papel.
