# Conceitos — Aula 10: FinOps e Sustentabilidade em Cloud

## Custo é um sintoma. Arquitetura é a causa

**Custo** em cloud não é só “quanto a conta veio”. É a materialização de decisões de desenho: quantos serviços são chamados por request, quanto dado trafega, quanto se armazena e por quanto tempo.

- Reduzir custo **sem mudar arquitetura** é paliativo.
- Sustentabilidade vem de **desenho**: menos hops, menos dados, menos retrabalho.

*“Custo revela o que a arquitetura decidiu.”*

---

## Custo revela decisões arquiteturais

Cada linha da fatura reflete uma escolha:

- **Muitos requests entre serviços** → fan-out, falta de BFF ou agregação.
- **Tráfego de rede alto** → payloads grandes, dados não filtrados, ausência de cache.
- **Compute caro** → retries em excesso, processamento duplicado, auto-scale mal configurado.
- **Storage crescendo** → dado velho não arquivado, banco transacional usado como data lake.

*“O que você paga é o espelho do que você desenhou.”*

---

## Performance, Confiabilidade e Custo

As três dimensões estão ligadas:

| Dimensão       | Se mal resolvida → impacto em custo                          |
|----------------|----------------------------------------------------------------|
| **Performance**| Latência alta → mais timeouts → mais retries → mais compute e rede |
| **Confiabilidade** | Falhas → retries → carga extra; sem backpressure → overload → mais instâncias |
| **Custo**      | Otimizar só custo sem olhar P e R pode quebrar SLO e gerar retrabalho |

Não dá para otimizar uma ignorando as outras. Arquitetura equilibra as três.

*“Performance ruim vira retry. Retry vira custo. Custo é sintoma.”*

---

## Onde o custo aparece: Compute, Banco, Rede, Storage, Observabilidade

### Compute

- Instâncias sobrando (auto-scale mal configurado).
- Processamento duplicado (mesmo dado calculado em vários lugares).
- Retries agressivos multiplicando chamadas.

### Banco de dados

- Queries pesadas por falta de índice ou modelo errado.
- Conexões em excesso (pool mal dimensionado).
- Banco transacional usado para analytics (data lake no lugar errado).

### Tráfego de rede

- Frontend (ou cliente) chamando **N serviços** em vez de um BFF.
- Payloads grandes e dados não filtrados (trazer tudo e filtrar no cliente).
- Fan-out distribuído: cada request do usuário vira dezenas de chamadas.

### Storage

- Dado que nunca expira ou é arquivado (crescimento contínuo).
- Backups e réplicas de dados que poderiam ser frios ou deletados.
- Índices e tabelas que crescem sem política de ciclo de vida.

### Observabilidade

- Log e métrica em excesso (volume e retenção altos).
- Tracing sem sampling em produção (custo de ingestão e armazenamento).
- Observabilidade bem desenhada **reduz** custo ao mostrar onde cortar.

*“Cada categoria da fatura tem uma causa arquitetural.”*

---

## BFF não é só front-end

**Backend for Frontend (BFF)** agrega chamadas e adapta respostas para um cliente (ex.: app mobile, web). Mas o papel dele não é só “organizar o front”.

- **Reduz chamadas**: 1 request do cliente → 1 request ao BFF → BFF fala com N backends e devolve 1 resposta.
- **Reduz tráfego**: BFF filtra e modela dados; o cliente não puxa tudo de vários serviços.
- **Centraliza retry e timeout**: evita que cada cliente faça seus próprios retries e multiplique carga.
- **Controle de custo**: menos round-trips, menos dados na rede, menos latência acumulada.

BFF é **ferramenta de arquitetura** para performance, confiabilidade e custo.

*“BFF é onde você decide quanto tráfego e quantas chamadas o cliente realmente precisa.”*

---

## Anti-pattern: frontend chamando N serviços

Quando o frontend (ou app) chama vários backends direto:

- **Retries duplicados**: cada cliente faz seu retry → mesma falha gera N vezes mais carga.
- **Latência acumulada**: o cliente espera a soma de todas as chamadas (e muitas vezes em série).
- **Tráfego desnecessário**: dados não filtrados; cada serviço manda “tudo” e o cliente descarta o que não usa.
- **Fan-out distribuído**: 1 tela = 5, 10, 20 requests. Custo de compute e rede explode em silêncio.

O custo não aparece como “um serviço caro”; aparece como “muitos requests pequenos” e “muita rede”. A causa é arquitetural.

*“Frontend chamando N serviços é a receita para custo e latência sem dono.”*

---

## Cache onde faz sentido

Cache **bem colocado** reduz:

- Chamadas a serviços e bancos (menos compute e I/O).
- Tráfego de rede (resposta próxima ao consumidor).
- Latência (resposta mais rápida).

Cache **mal usado** aumenta:

- Custo de memória/armazenamento.
- Complexidade (invalidação, consistência).
- Risco de dado desatualizado.

Onde faz sentido: leituras frequentes, dado que muda pouco, respostas pesadas ou custosas de calcular. Onde não faz sentido: dado sempre fresco, writes, dados já baratos de obter.

*“Cache é decisão de arquitetura: onde colocar e o que colocar define custo e consistência.”*

---

## Dado velho custa dinheiro

- **Storage cresce sem controle**: retenção indefinida, sem política de arquivamento ou exclusão.
- **Índices ficam mais caros**: mais dados → mais I/O e mais custo de manutenção.
- **Queries mais lentas**: tabelas gigantes sem partição ou lifecycle.
- **Backup e réplica mais caros**: copiar e manter dados que ninguém usa.

Solução: lifecycle claro (arquivar, mover para frio, deletar), particionamento, e separar dado quente (transacional) de dado frio (analytics/histórico).

*“Dado que não vira decisão vira custo.”*

---

## Banco transacional não é data lake

- **Transacional**: baixa latência, consistência forte, volume de writes/reads previsível. Custo por GB e por IOPS é alto.
- **Data lake / analytics**: grandes volumes, leituras pesadas, batch. Custo por GB tende a ser menor; modelo de cobrança diferente.

Usar banco transacional para analytics, relatórios pesados ou histórico infinito:

- Estressa o banco (queries lentas, locks).
- Aumenta custo (storage e IOPS caros).
- Dificulta escalar cada caso de uso de forma independente.

Arquitetura correta: transacional para transações; data lake ou warehouse para analytics e histórico, com pipeline e lifecycle definidos.

*“Banco transacional caro não deve ser depósito de tudo.”*

---

## Toggle é ferramenta arquitetural

Feature toggles não servem só para “ligar/desligar feature”. Servem para:

- **Rollout gradual**: liberar para % do tráfego e controlar impacto (incluindo custo).
- **Kill switch**: desligar um caminho caro ou instável sem deploy.
- **Experimentos**: comparar comportamento (e custo) de duas implementações.
- **Desligar integrações caras** em horários de pico ou em regiões específicas.

Toggle permite **mudar comportamento em produção** sem redeploy — e portanto controlar custo e risco de forma arquitetural.

*“Toggle é o interruptor da arquitetura em produção.”*

---

## Auto-scale mal configurado

- **Scale-out rápido, scale-in lento**: pico sobe e instâncias ficam ociosas por muito tempo.
- **Métricas erradas**: escalar por CPU quando o gargalo é I/O ou rede.
- **Mínimo alto desnecessário**: “sempre 5 instâncias” sem necessidade.
- **Sem limite máximo**: um bug ou ataque pode subir centenas de instâncias e explodir a fatura.

Auto-scale bem configurado usa métricas corretas, limites mín/máx conscientes e políticas de scale-in que não sacodem o sistema. Mal configurado, vira fonte de custo e instabilidade.

*“Auto-scale sem critério é custo automático.”*

---

## Sustentabilidade em cloud

Sustentabilidade não é só “usar menos”. É:

- **Eficiência**: mesma capacidade com menos recurso (arquitetura, cache, lifecycle).
- **Visibilidade**: saber onde cada real está indo (observabilidade, tagging, FinOps).
- **Ciclo de vida**: dado e recurso com início e fim definidos.

Custo bem controlado e arquitetura enxuta reduzem desperdício de energia e recurso — e tornam o sistema sustentável no longo prazo.

*“Sustentabilidade em cloud começa no desenho do sistema.”*

---

## Fechamento técnico

*“Custo é um sintoma. Arquitetura é a causa.”*  
*“Corte custo na arquitetura, não só no dashboard.”*
