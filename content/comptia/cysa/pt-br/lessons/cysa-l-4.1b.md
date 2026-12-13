---
id: cysa-l-4.1b
exam: cysa
lang: pt-br
title: Métricas de gerenciamento de vulnerabilidades, SLAs e engajamento das partes interessadas
summary: Como definir SLAs de correção, escolher e calcular métricas de gerenciamento de vulnerabilidades, criar painéis que orientem ações e trabalhar com responsáveis por ativos, fabricantes e liderança para manter as correções em andamento.
---

## Cenário

Seis meses após o início dos novos relatórios do hospital, o CIO pede ao responsável por vulnerabilidades que defina SLAs formais de correção, inclua-os nos acordos de serviço de TI e apresente um painel na reunião mensal de operações. Líderes de equipe temem que os SLAs sejam impossíveis de cumprir e que o painel seja usado para culpá-los. O responsável precisa criar metas e métricas justas, mensuráveis e que melhorem a segurança.

## O que você precisa saber

### Definição de SLAs de correção

Um SLA define o prazo máximo para corrigir uma vulnerabilidade, geralmente conforme o nível de risco. Um SLA baseado em risco considera:

- **Severidade**, como faixas da pontuação base CVSS.
- **Exploração:** vulnerabilidades com exploração conhecida no mundo real recebem os prazos mais curtos.
- **Exposição:** ativos acessíveis pela internet antes dos internos.
- **Criticidade do ativo:** sistemas com dados sensíveis ou serviços essenciais primeiro.

| Faixa de risco | Critérios de exemplo | Meta |
|---|---|---|
| Emergencial | Exploração conhecida, exposição à internet | 72 horas |
| Crítica | CVSS 9.0 ou maior, ou exploração conhecida em ambiente interno | 15 dias |
| Alta | CVSS de 7.0 a 8.9 | 30 dias |
| Média | CVSS de 4.0 a 6.9 | 90 dias |
| Baixa | Abaixo de 4.0 | Próxima janela de manutenção ou aceitação |

As metas devem ser acordadas com a liderança de TI e refletir a capacidade real de manutenção. SLAs irrealistas geram exceções em toda parte. Defina claramente quando o relógio começa (primeira detecção) e termina (correção verificada por nova varredura).

### Métricas importantes

- **Tempo médio para corrigir (MTTR):** média de dias entre detecção e correção verificada, por faixa e equipe.
- **Cumprimento do SLA:** percentual de achados corrigidos dentro do prazo.
- **Idade do backlog:** quantidade de achados abertos por faixa de idade (0 a 30, 31 a 90, mais de 90 dias).
- **Cobertura:** percentual de ativos inventariados examinados e parcela com varredura autenticada.
- **Saúde das exceções:** quantidade de exceções ativas e vencidas e as que não têm controles compensatórios.
- **Tendência de risco:** pontuação ponderada, como achados multiplicados pela criticidade do ativo, ao longo do tempo.
- **Atraso de patch:** dias entre o lançamento pelo fabricante e a implantação em plataformas importantes.

### Painéis

Bons painéis exibem poucas métricas com consistência, tendências e responsáveis. Use visões por equipe para que cada responsável veja seu trabalho e uma visão executiva de tendências gerais. Evite métricas de vaidade, como quantidade total de varreduras. Mostre fontes e definições dos dados para criar confiança.

### Engajamento das partes interessadas

- **Responsáveis por ativos:** combine prioridades, forneça instruções claras de correção e verifique prontamente por nova varredura.
- **Gerenciamento de mudanças:** crie mudanças padrão pré-aprovadas para aplicação de patches de rotina.
- **Fabricantes:** acompanhe datas de correção prometidas e escale por meio de contratos.
- **Liderança:** apresente decisões necessárias, como orçamento, indisponibilidade e aceitação de risco, não somente problemas.
- **Reconhecimento:** destaque equipes que melhoraram.

### Processo de exceção

Exceções precisam de solicitação com justificativa, controles compensatórios, aprovação do responsável pelo risco, data de validade e revisões periódicas. Relate a quantidade de exceções de forma transparente. Um número crescente representa um indicador de risco.

### Benchmarks e contexto

Números ganham significado com contexto. Compare MTTR e cumprimento de SLA ao longo do tempo para a mesma equipe, não entre equipes muito diferentes. Uma equipe que mantém equipamentos médicos especializados não terá o mesmo desempenho de uma equipe de notebooks com aplicação automática de patches. Ao apresentar tendências, explique mudanças no escopo: adicionar um local à varredura aumenta os achados abertos sem indicar piora da segurança. Ao comparar com outras organizações, use relatórios do setor com cuidado e priorize suas próprias tendências e riscos.

### Relação entre métricas e decisões de risco

Métricas são mais úteis quando levam a decisões: aprovar janelas de manutenção, financiar automação, substituir sistemas sem suporte ou aceitar riscos específicos conscientemente. Termine cada revisão do painel com as decisões necessárias e registre-as para que a reunião gere ações, não somente discussão.

## Como funciona na prática

```text
SLA policy v1 (approved by CIO)
  - Clock starts at first detection; stops at verified fix in rescan
  - Emergency 72h, Critical 15d, High 30d, Medium 90d
Monthly dashboard (operations meeting)
  Team        Open crit  SLA attain  MTTR crit  Overdue >90d  Exceptions (expired)
  Servers          4        88%        11 d          2              5 (0)
  Network          1        92%         9 d          0              2 (0)
  Clinical eng.    9        40%        48 d         14             12 (3)
  Web              0       100%         6 d          0              0 (0)
Actions
  - Clinical engineering: vendor meeting on device patch program; renew 3 expired exceptions
    with updated compensating controls or escalate to risk committee
  - Servers: standard change approved for monthly OS patching -> expected MTTR 8 d
```

O cálculo do MTTR de uma equipe é simples depois de exportar os dados:

```text
MTTR (critical, Servers) = sum(fix_date - detect_date) / number_fixed
                         = (10 + 12 + 9 + 13) / 4 = 11 days
```

### Evite incentivos indesejados

Se equipes forem avaliadas somente por quantidade, podem corrigir primeiro itens fáceis e de baixo risco. Pondere métricas pelo risco e acompanhe separadamente achados críticos e explorados. Se falhas no SLA resultarem em culpa, as equipes poderão ocultar ativos das varreduras. Incentive cobertura e transparência.

### Melhoria contínua

Revise os SLAs anualmente. Quando a automação melhorar, por exemplo, com aplicação automática de patches em notebooks, as metas podem ficar mais rigorosas. Compartilhe resultados antes e depois com a liderança para justificar investimento em ferramentas e equipe.

### Comunicação de mudanças em métricas

Ao mudar uma definição de métrica, meta de SLA ou escopo de varredura, avise antes do próximo relatório e mostre os valores antigos e novos lado a lado durante um período. Saltos sem explicação no painel prejudicam rapidamente a confiança. Uma nota curta ajuda todos a interpretar os dados da mesma forma. Mantenha um histórico das mudanças no próprio painel, com data e motivo.

Convide líderes de equipe a sugerir melhorias no painel a cada trimestre. Métricas que os responsáveis ajudaram a definir têm mais probabilidade de serem aceitas e usadas.

Registre as sugestões e a decisão tomada.

Publique as mudanças acordadas no próximo painel mensal para que todos as vejam.

## Erros comuns

- **Definir SLAs que ignoram exploração e exposição.**
- **Parar o relógio ao fechar o chamado**, em vez de aguardar a confirmação da correção na nova varredura.
- **Acompanhar métricas demais** que ninguém lê.
- **Usar painéis para culpar equipes**, incentivando o ocultamento de ativos.
- **Manter exceções sem validade ou revisão.**

## Foco do exame

- Defina SLAs de correção baseados em risco.
- Calcule e interprete MTTR, cumprimento de SLA, idade do backlog e cobertura.
- Crie painéis e relatórios que orientem ações.
- Envolva responsáveis, fabricantes e liderança e gerencie exceções.

## Resumo

- Baseie SLAs em severidade, exploração, exposição e criticidade do ativo.
- Verifique correções com nova varredura antes de parar o relógio.
- Acompanhe poucas métricas ponderadas pelo risco e com definições claras.
- Use painéis para apoiar equipes, não para culpá-las.
- Gerencie exceções com responsáveis, controles e prazo de validade.
