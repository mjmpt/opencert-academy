---
id: itil-l-1.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: pt-br
title: "Relacionamentos de serviço e papéis das partes interessadas"
summary: "Explicar relacionamentos de serviço e papéis responsáveis dentro deles."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Auditoria de TI em clínicas após fusão
Um grupo hospitalar reuniu **três clínicas regionais** em uma única organização compartilhada de serviços de TI. **Seis meses** depois, superusuários das clínicas ainda ignoram o Service Desk e ligam para seu técnico local favorito. Finanças pergunta quem autorizou uma mudança arriscada no banco de dados durante o fim de semana, que atrasou consultas na segunda-feira. Um fornecedor externo culpa um “atraso contratual” sem deixar registro. Antes da próxima mudança de fim de semana afetar os agendamentos de pacientes, a direção de serviços precisa mapear os **papéis responsáveis das partes interessadas** no relacionamento de serviço.
:::

## Como relacionamentos de serviço conectam papéis em um fluxo de valor

Um **relacionamento de serviço** é a cooperação contínua entre um **provedor de serviço** e um **consumidor de serviço**, muitas vezes apoiada por equipes internas, **fornecedores** e **parceiros**. Juntos, eles cocriam valor por meio da provisão, do consumo e do gerenciamento do relacionamento.

Relacionamentos saudáveis são administrados ativamente como qualquer outro ativo organizacional. Depois de uma fusão como a das três clínicas, hábitos antigos continuam: superusuários ligam para contatos pessoais, gerentes pedem ajustes no banco de dados por conversas informais e fornecedores trabalham com cláusulas estreitas de hardware, supondo que outra pessoa cuida da estabilidade dos agendamentos. Quando expectativas, autoridade para assumir riscos e caminhos de escalonamento não são documentados, canais pessoais substituem o fluxo oficial. Depois de um incidente, ninguém consegue explicar quem aceitou o risco para o negócio.

Uma governança clara do relacionamento resolve três problemas de uma vez:

1. **Elimina canais de suporte paralelos:** Incidentes e mudanças passam por caminhos registrados. Repetições e interrupções nas clínicas viram tendências visíveis, não favores privados.
2. **Atribui a aceitação de risco a uma pessoa identificada:** Quando uma mudança de fim de semana ou um contorno temporário traz risco operacional ou de conformidade, um papel responsável aprova e registra a decisão.
3. **Separa a entrega do fornecedor da responsabilidade do provedor pelo resultado:** O fornecedor responde pelo que foi contratado; o provedor interno continua responsável por reunir todos os componentes e entregar uma experiência confiável de agendamento.

## Papéis centrais das partes interessadas e limites de decisão

Uma pessoa pode exercer mais de um papel em uma clínica pequena. Ainda assim, registrar **qual papel** tem autoridade para cada ação evita decisões sem autoria:

| Papel da parte interessada | Dever principal no relacionamento | Limite de autoridade | Confusão comum a evitar |
|---|---|---|---|
| **Consumidor do serviço** | Usa o serviço, fornece insumos operacionais e avalia resultados percebidos | Relata experiência e impacto no resultado | Supor que todo consumidor aprova orçamento |
| **Provedor do serviço** | Desenvolve, opera e apoia os recursos do serviço | Entrega conforme oferta e níveis de serviço acordados | Supor que técnicos podem aceitar sozinhos risco clínico |
| **Fornecedor** | Entrega hardware, software ou suporte especializado contratado | Cumpre entregáveis definidos no contrato e relata defeitos | Tratar fornecedor contratado como responsável pelo resultado completo do consumidor |
| **Patrocinador** | Autoriza orçamento e defende investimento estratégico na liderança | Aprova financiamento e escopo estratégico | Esperar que a pessoa patrocinadora administre riscos diários |
| **Service Owner** | Responde pelo resultado de ponta a ponta e pelo risco operacional de um serviço nomeado | Aceita contornos operacionais e autoriza trocas de risco no nível do serviço | Deixar a aceitação de risco desaparecer em conversas informais |
| **Papel de relacionamento de negócio** | Traduz limites do provedor em prioridades do consumidor | Facilita revisões, alinhamento de demanda e melhoria conjunta | Transformar revisões em defesa unilateral de SLA |

## Gerenciar ativamente interesses divergentes

As partes interessadas priorizam coisas diferentes. Provedores protegem esforço operacional e estabilidade; consumidores pedem resultados rápidos e menos atrito; patrocinadores protegem o retorno do investimento. Os interesses se cruzam, mas não se alinham sozinhos.

O **gerenciamento de relacionamentos** traz tensões à tona por meio de:

- **Revisões de serviço curtas e recorrentes**, que analisam evidências compartilhadas de resultados, em vez de cerimônias contratuais anuais.
- **Registros explícitos de aceitação de risco**, que nomeiam o Service Owner que aprovou um contorno ou janela de mudança no fim de semana.
- **Registros publicados do relacionamento**, atualizados quando mudam o escopo da clínica, os contratos de fornecedores ou os contatos principais. Isso encerra o hábito de manter uma “versão privada da verdade”.

```text
Mapa de papéis do serviço de agendamento das clínicas após a fusão:
- Serviço:                 suporte ao ambiente das clínicas e ao agendamento de pacientes
- Consumidores:            equipes regionais e gerentes das clínicas
- Provedor:                organização unificada de serviços de TI do hospital
- Fornecedores:            operadora de rede e fornecedor de estações médicas
- Patrocinador:            diretor de operações (autoriza financiamento anual)
- Service Owner:           responsável por sistemas clínicos (única autoridade para aceitar risco de mudança)
- Ritmo de revisão:        revisão compartilhada quinzenal + aprovações registradas de mudanças de fim de semana
```

### Auditar o mapa de papéis antes da próxima mudança de fim de semana

Para comprovar que o mapa funciona sob pressão e não ficou só na parede, a direção de serviços faz três verificações antes da próxima janela de manutenção programada do banco de dados:

1. **Conformidade dos canais:** Revisar tickets das últimas **duas semanas**. Solicitações de superusuários devem entrar pelo Service Desk, não pelos celulares pessoais dos técnicos locais. Um pedido encontrado em canal paralelo é registrado retroativamente e encaminhado para o fluxo padrão.
2. **Rastro de aprovação de mudança e risco:** Inspecionar o ticket da próxima manutenção de fim de semana. O impacto sobre consultas de segunda-feira precisa estar documentado, o tempo de rollback definido e a aceitação do risco assinada pelo **Service Owner de Sistemas Clínicos**, não por técnico ou representante do fornecedor.
3. **Alinhamento dos limites do fornecedor:** Confirmar contatos escritos de escalonamento e expectativas de resposta para o fornecedor das estações e a operadora de rede. Esses itens devem aparecer na pauta da revisão quinzenal, sem desculpas ambíguas de “atraso contratual”.

Quando o diretor de operações (patrocinador), gerentes de clínicas (consumidores), Service Owner de Sistemas Clínicos (responsabilidade do provedor) e fornecedores atuam dentro de sua autoridade, a manutenção no fim de semana deixa de surpreender equipes na segunda-feira.

### Evitar três quebras comuns de relacionamento após a fusão

Organizações de serviço integradas raramente falham por falta de habilidade técnica. Falham quando hábitos informais antigos colidem com uma governança compartilhada nova. Três proteções fecham essas lacunas:

- **Encerrar contornos por contato direto com técnicos de forma transparente:** Fazer uma conversa de **15 minutos** na clínica e oferecer um formulário urgente de entrada em um clique. Superusuários recebem ajuda oficial mais rápida que uma ligação para celular pessoal.
- **Exigir registros visíveis das transferências a fornecedores:** O fornecedor de estações e a operadora registram cada horário de despacho e estado do defeito no sistema compartilhado de tickets, não em conversas privadas por e-mail.
- **Publicar uma matriz de autoridade de uma página:** Indicar quais mudanças um técnico pode fazer com critérios padrão pré-aprovados e quais trocas de risco operacional exigem assinatura escrita do Service Owner.

### Diferenciar opções semelhantes sobre itil-1.5

Questões sobre relacionamentos de serviço testam se você atribui autoridade ao papel correto do ITIL:

- Orçamento e patrocínio estratégico pertencem ao **Patrocinador**; uso diário e relato de resultados ao **Consumidor**; entregáveis contratados ao **Fornecedor**.
- Responsabilidade pelo resultado de ponta a ponta e aceitação de risco operacional, como em contornos ou mudanças arriscadas, pertencem ao **Service Owner** nomeado, não a um fornecedor ou técnico de linha de frente.
- Prefira **revisões regulares baseadas em evidências** e registros documentados do relacionamento a confiança informal, favores de técnicos e reuniões contratuais apenas anuais.

:::predict Pense antes de conferir: durante um incidente na sexta-feira à tarde, um fornecedor externo de estações propõe um contorno temporário que ignora os registros normais de auditoria até segunda-feira. A pessoa gerente da conta do fornecedor pode autorizar isso pelo hospital?
**Não.** O fornecedor pode sugerir opções e explicar o impacto técnico. Só o **Service Owner interno responsável**, com consulta clínica e de governança quando necessária, tem autoridade para aceitar riscos operacionais e de conformidade em nome do consumidor.
:::

:::warning Padrões de falha na governança de relacionamentos
- **Depender de canais com o “técnico favorito”:** favores informais reduzem visibilidade e dados de tendência e deixam zero trilha de auditoria quando algo falha.
- **Deixar a aceitação de risco anônima:** mudanças de fim de semana e contornos temporários precisam identificar quem aceitou o impacto ao consumidor.
- **Confundir entregáveis do fornecedor com responsabilidade pelo serviço:** componentes contratados apoiam o serviço; o provedor interno responde pelo resultado completo.
- **Fazer revisão apenas uma vez ao ano:** doze meses sem verificar expectativas permitem que desalinhamentos silenciosos virem disputas formais.
:::

:::exam-lens ITIL Foundation (Version 5), pontos de verificação de itil-1.5
- Identifique os **papéis das partes interessadas** no cenário: consumidor, provedor, fornecedor, patrocinador, Service Owner e papel de relacionamento de negócio.
- Atribua a **aceitação de risco operacional** por mudanças e contornos ao **Service Owner** nomeado, nunca a um contato informal ou fornecedor externo.
- Prefira **revisões de serviço** regulares, apoiadas por registros compartilhados, a suposições não documentadas ou rituais contratuais anuais.
:::
