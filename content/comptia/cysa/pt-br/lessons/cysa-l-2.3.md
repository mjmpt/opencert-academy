---
id: cysa-l-2.3
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.3
lang: pt-br
title: Priorização e mitigação de vulnerabilidades
summary: Como usar CVSS, EPSS, o catálogo CISA KEV e o contexto de negócio para decidir o que corrigir primeiro, além de correções comuns para
  falhas web e de sistema.
origin: ai-draft
sources:
- url: https://www.first.org/cvss/
  title: Common Vulnerability Scoring System (FIRST)
  checked: 2026-11-23
  expect:
  - common vulnerability scoring system
- url: https://www.first.org/epss/
  title: Exploit Prediction Scoring System (FIRST)
  checked: 2026-11-23
  expect:
  - exploit prediction scoring system
- url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
  title: Known Exploited Vulnerabilities Catalog (CISA)
  checked: 2026-11-23
  expect:
  - known exploited vulnerabilities
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
A varredura de segunda-feira mostra 9.400 achados abertos, dos quais 612 têm severidade Crítica ou Alta. A equipe de patches consegue fazer cerca de 80 mudanças por semana. O CISO pergunta quais 80. Ordenar por CVSS coloca no início da lista uma escalação local de privilégios em um servidor de laboratório. Enquanto isso, uma vulnerabilidade do gateway VPN, com nota 8.8, está em uma lista governamental de falhas exploradas no mundo real. Priorizar significa decidir o que corrigir primeiro usando mais que uma pontuação e explicar a ordem aos responsáveis pelos sistemas.
:::

## O que você precisa saber

### Por que severidade não é risco

CVSS Base mede a gravidade potencial de uma falha em um cenário padrão de pior caso. Risco acrescenta três fatores ignorados pela pontuação: probabilidade de exploração, exposição do ativo e importância do ativo. O NIST SP 800-40 Rev. 4 trata patches como gerenciamento de manutenção baseado em risco. Use a pontuação base como ponto de partida, não como veredito.

### Fatores para decidir prioridade

| Fator | Pergunta | Fonte |
| --- | --- | --- |
| Severidade | Qual é o dano potencial da falha? | CVSS base, avaliação do fabricante |
| Probabilidade de exploração | Alguém deve explorá-la em breve? | EPSS, disponibilidade de exploit |
| Exploração conhecida | Ela já está sendo explorada? | Catálogo CISA KEV, avisos do fabricante e ISAC |
| Exposição | Um invasor consegue alcançá-la? | Posição na rede, exposição à internet, segmentação |
| Criticidade do ativo | O que o ativo faz ou contém? | CMDB, análise de impacto no negócio |
| Controles compensatórios | Algo já bloqueia a exploração? | Regra WAF, segmentação, EDR |
| Esforço e risco de correção | Quanto custa corrigir e o que pode parar? | Gerenciamento de mudanças |
| Prazos regulatórios | Alguma regra exige uma data? | Requisitos de conformidade |

### EPSS e KEV

- O **Exploit Prediction Scoring System (EPSS)**, mantido pela FIRST, estima de 0 a 1 a probabilidade de uma CVE ser explorada no mundo real nos próximos 30 dias. Uma CVE com EPSS 0.92 e CVSS Média pode merecer atenção antes de outra com 9.8 e EPSS 0.001.
- O catálogo **Known Exploited Vulnerabilities (KEV)** da CISA lista vulnerabilidades com evidências de exploração ativa. Agências civis federais dos EUA precisam corrigir os itens listados até uma data limite, e muitas organizações privadas usam a lista como sinal forte. Se a vulnerabilidade está no KEV e você também a tem, trate-a como urgente.
- Código de exploit em repositórios públicos ou frameworks de exploração aumenta a probabilidade, mesmo antes de a falha entrar no KEV.

### Contexto do ambiente

- **Exposição.** Sistemas acessíveis pela internet têm prioridade sobre os internos. Uma falha acessível apenas de uma VLAN de gerenciamento protegida por MFA tem prioridade menor.
- **Criticidade do ativo.** Controladores de domínio, provedores de identidade, sistemas de pagamento e servidores de backup ficam acima de máquinas de laboratório.
- **Sensibilidade dos dados.** Uma falha média em um banco com registros de saúde pode superar uma falha alta em um quiosque.
- **Caminho de ataque.** Uma falha baixa em um jump host conectado a tudo pode servir de ponte.
- **Controles compensatórios.** Uma regra WAF que bloqueia o padrão de exploit ou uma rede isolada reduz a urgência, mas não elimina a vulnerabilidade.

### Metas de nível de serviço

Organizações definem prazos de correção conforme a prioridade, por exemplo, 48 horas para falhas críticas exploradas e expostas à internet, 14 dias para outras críticas, 30 dias para altas e 90 dias para médias. Defina metas realistas, aprovadas pela gerência e acompanhadas.

## Como funciona na prática

Crie uma classificação repetível para os 612 achados.

**1. Enriqueça cada CVE.** Junte os achados com dados CVSS, EPSS e KEV e com as tags dos ativos.

```text
CVE             CVSS  EPSS   KEV  Asset                Exposure   Criticality
CVE-2023-4966   9.4   0.97   yes  vpn-gw-01            Internet   High
CVE-2024-3400   10.0  0.96   yes  fw-edge-02           Internet   High
CVE-2022-31705  8.2   0.01   no   lab-esx-03           Internal   Low
CVE-2021-44228  10.0  0.97   yes  inventory-api-02     Internal   Medium
CVE-2023-12345  5.9   0.62   no   shop-web-03          Internet   High
```

(Os identificadores ilustram o padrão. Consulte sempre os dados atualizados.)

**2. Aplique regras.** Um esquema simples:

```text
P1: KEV = sim E exposição = Internet -> 48 horas
P2: KEV = sim OU (EPSS >= 0.5 E criticidade >= Média) -> 7 dias
P3: CVSS >= 7.0 E (Internet OU criticidade = Alta) -> 14 dias
P4: CVSS >= 7.0 nos demais casos -> 30 dias
P5: todos os demais -> próximo ciclo ou 90 dias
```

**3. Execute como consulta.** Exemplo em SIEM ou ferramenta de dados:

```text
| inputlookup findings.csv
| lookup kev.csv cve OUTPUT kev
| lookup epss.csv cve OUTPUT epss
| eval priority=case(kev="yes" AND exposure="Internet","P1",
                     kev="yes" OR (epss>=0.5 AND crit!="Low"),"P2",
                     cvss>=7 AND (exposure="Internet" OR crit="High"),"P3",
                     cvss>=7,"P4", true(),"P5")
| stats count by priority
```

Resultado: 3 achados P1, 21 P2, 70 P3, 140 P4 e os restantes P5. Agora há 24 itens a tratar nesta semana e uma justificativa defensável para cada um.

**4. Comunique.** Para cada P1, envie ao responsável pelo sistema o ativo, a CVE, o motivo da urgência, como presença no KEV e exposição à internet, a correção e o prazo. Inclua a medida provisória se não for possível aplicar o patch a tempo, como patch virtual ou isolamento.

**5. Reclassifique quando houver novidades.** Uma nova entrada no KEV ou a publicação de um exploit aumenta a prioridade. Repita a classificação ao menos semanalmente.

### Comparação de exemplos

| Achado | CVSS | Ordem só por CVSS | Ordem por risco | Motivo |
| --- | --- | --- | --- | --- |
| Escalação local em servidor de laboratório | 9.8 | 1 | Última | Sem exposição, sem dados e sem exploração |
| Falha VPN listada no KEV | 8.8 | 3 | Primeira | Explorada agora, exposta à internet, permite acesso à rede |
| Falha web com exploit público em site de pagamento | 6.5 | 8 | Segunda | Exploração provável, exposta e com dados valiosos |

### Exemplo resolvido: transformar uma lista priorizada em decisão de alteração

Um gerente de vulnerabilidades recebe três constatações antes da reunião semanal de mudanças. A primeira é uma falha de VPN listada no KEV em um gateway usado por funcionários remotos. A segunda é um problema com CVSS alto em um servidor de desenvolvimento sem rota a partir das redes de usuários ou da Internet. A terceira é uma falha web de gravidade média no portal público de pagamentos. O comitê precisa de uma ordem e justificativa defensável, não de um número copiado do scanner.

O gerente primeiro confirma que produto e versão correspondem ao ativo afetado. Um inventário desatualizado pode tornar irrelevante para certo host um comunicado correto. O responsável pela VPN confirma a versão do gateway e a equipe consulta as orientações de correção do fornecedor. Como a falha tem exploração conhecida e o gateway está exposto, o gerente solicita a primeira janela segura. O responsável verifica redundância, configuração de backup e plano de reversão. Se não for possível corrigir imediatamente, a equipe documenta uma redução temporária da exposição e uma data definida para reavaliação.

Para o servidor de desenvolvimento, o gerente verifica se o isolamento é real. O host ainda precisa de correção, mas sua acessibilidade atual e função de negócio permitem uma janela posterior. Se adiada, a exceção precisa ter escopo restrito, responsável e prazo. Para o portal de pagamentos, a equipe confirma que o componente vulnerável está no caminho das solicitações e que a atualização passou pelos testes de homologação. Ela é agendada depois da alteração no gateway, enquanto o responsável pela aplicação prepara o monitoramento e a reversão.

O registro inclui gravidade CVSS, contexto EPSS, estado no KEV, exposição do ativo, importância dos dados e do serviço, salvaguardas conhecidas, responsável, prazo e justificativa. Esses campos explicam por que constatações com pontuações semelhantes recebem datas diferentes. Também permitem reavaliar o caso quando a exposição muda ou surge um novo comunicado. O gerente revisa a ordem no ciclo seguinte, pois risco é uma decisão atual, não uma propriedade permanente do chamado.

:::predict A equipe tem duas constatações em aberto: uma falha com pontuação menor em uma VPN voltada à Internet e listada no KEV, e um problema local com pontuação maior em um host de laboratório isolado. Qual deve receber a janela de alteração mais próxima?
Priorize a falha da VPN, pois a exploração confirmada, a exposição à Internet e o acesso à rede de negócios elevam seu risco prático. Consulte EPSS e CVSS para obter contexto; depois verifique o produto afetado e a correção disponível. O problema do laboratório ainda precisa de responsável e data de revisão, mas sua pontuação base maior não supera a exposição imediata e as evidências de exploração da VPN.
:::

```oca-lab
{
  "id": "cysa-23-priority-branch-v1",
  "type": "branch",
  "title": "Escolha a primeira alteração de vulnerabilidade",
  "start": "gateway",
  "nodes": {
    "gateway": {
      "prompt": "O gateway VPN está voltado à Internet e sua falha confirmada aparece no KEV. A correção passou pela homologação. Qual solicitação recebe a primeira janela?",
      "choices": [
        {
          "label": "Corrija o host de laboratório isolado porque seu CVSS é maior",
          "verdict": "avoid",
          "outcome": "O gateway exposto continua sendo o risco de negócio mais urgente.",
          "explain": "A pontuação base, sozinha, omite o estado de exploração e o contexto de acessibilidade do serviço."
        },
        {
          "label": "Agende a correção da VPN na primeira janela segura",
          "verdict": "best",
          "outcome": "O gateway exposto e explorado ativamente é tratado primeiro.",
          "explain": "A presença no KEV, a exposição externa e a correção validada justificam o agendamento urgente.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "O gateway não pode ser corrigido até uma breve janela de manutenção amanhã. O que o responsável deve registrar hoje?",
      "choices": [
        {
          "label": "Encerre a constatação porque uma janela de manutenção foi agendada",
          "verdict": "avoid",
          "outcome": "A condição vulnerável continua presente e sem acompanhamento.",
          "explain": "Uma alteração futura agendada não prova que a correção foi concluída."
        },
        {
          "label": "Registre uma redução temporária e delimitada da exposição e o prazo da correção",
          "verdict": "best",
          "outcome": "O risco tem responsável, ação provisória e acompanhamento datado.",
          "explain": "Uma medida temporária não substitui a correção validada e agendada."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Ordenar somente por CVSS.** Isso consome esforço em falhas inacessíveis enquanto vulnerabilidades exploradas aguardam.
- **Ignorar os dados dos ativos.** Sem inventário e criticidade, a priorização é um palpite. Corrija também a CMDB.
- **Tratar EPSS como certeza.** É uma probabilidade, não um veredito. Mesmo um valor baixo representa alguma chance.
- **Tornar controles compensatórios permanentes.** Uma regra WAF temporária precisa de prazo e plano para aplicar o patch.
- **Pular a conversa com os responsáveis.** Uma classificação que ninguém aceita não produz resultado. Combine os níveis de serviço antecipadamente.
- **Nunca reclassificar.** A prioridade muda quando a exploração começa.
:::

:::exam-lens Foco do exame
- Classifique um conjunto de vulnerabilidades usando severidade, exploração, exposição e valor do ativo.
- Explique o que EPSS e KEV acrescentam ao CVSS e quando cada um pesa mais.
- Escolha um prazo de correção e justifique-o.
- Reconheça quando controles compensatórios podem ser uma medida temporária.
- Identifique os dados ausentes que impedem uma boa priorização, como inventário.
:::

## Resumo

- O risco combina ameaça, vulnerabilidade e impacto no contexto. CVSS representa somente parte disso.
- KEV indica exploração ativa, EPSS estima probabilidade, e exposição e criticidade definem a gravidade.
- Transforme a lógica em regras e consultas para tornar a classificação consistente e repetível.
- Relacione prioridades a prazos de correção acordados e reclassifique quando surgirem novas informações sobre ameaças.
- Explique a classificação aos responsáveis em termos de negócio.
