---
id: cysa-l-3.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.1
lang: pt-br
title: 'Frameworks de metodologia de ataque: Kill Chain, Diamond Model e MITRE ATT&CK'
summary: Como Cyber Kill Chain, Diamond Model of Intrusion Analysis e MITRE ATT&CK descrevem ataques, em que diferem e como o analista os usa
  para estruturar investigações, detecções e relatórios.
origin: ai-draft
sources:
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-24
  expect:
  - tactics
- url: https://attack.mitre.org/techniques/T1566/
  title: Phishing, technique T1566 (MITRE ATT&CK)
  checked: 2026-11-24
  expect:
  - phishing
- url: https://attack.mitre.org/techniques/T1059/001/
  title: 'Command and Scripting Interpreter: PowerShell, technique T1059.001 (MITRE ATT&CK)'
  checked: 2026-11-24
  expect:
  - powershell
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
O SOC de uma seguradora regional encerra um incidente: um e-mail de phishing levou a uma macro maliciosa, que executou um comando PowerShell codificado, baixou um loader e começou a varrer servidores internos de arquivos antes que o EDR isolasse o notebook. O CISO pede duas coisas à equipe de analistas: uma explicação clara para o conselho de como o ataque funcionou e uma lista dos pontos em que as defesas poderiam tê-lo interrompido antes. Um framework comum transforma um conjunto de alertas em uma narrativa útil para executivos e engenheiros.
:::

## O que você precisa saber

### Por que frameworks importam

Frameworks de ataque oferecem uma linguagem comum aos analistas. Ajudam a:

- **Estruturar uma investigação:** o que ocorreu antes e depois do alerta analisado?
- **Encontrar lacunas:** quais etapas não tinham detecção ou prevenção?
- **Comunicar:** explicar incidentes de modo consistente a gerentes, equipes e parceiros.
- **Planejar detecções e testes:** relacionar regras, buscas e exercícios a comportamentos conhecidos de adversários.

### Cyber Kill Chain

A **Cyber Kill Chain** da Lockheed Martin descreve uma invasão em sete etapas:

1. **Reconnaissance:** pesquisar o alvo, como funcionários, formatos de e-mail e serviços expostos.
2. **Weaponization:** criar a carga, por exemplo, um documento malicioso com macro.
3. **Delivery:** enviá-la por e-mail, web ou USB.
4. **Exploitation:** a carga é executada explorando uma falha ou ação do usuário.
5. **Installation:** o malware estabelece persistência.
6. **Command and control (C2):** o invasor obtém um canal para controlar o sistema.
7. **Actions on objectives:** roubo de dados, criptografia ou sabotagem.

A ideia principal do modelo é que **romper qualquer elo interrompe a cadeia** e que as primeiras etapas são mais baratas de defender. Limitações: é linear, concentra-se em invasões com malware que atravessam o perímetro e detalha menos as atividades na rede após o primeiro acesso.

### Diamond Model of Intrusion Analysis

O **Diamond Model** descreve cada evento de invasão com quatro características centrais, conectadas como um diamante:

- **Adversary:** quem está por trás do ataque.
- **Capability:** ferramentas e técnicas usadas, como malware e exploits.
- **Infrastructure:** o que o adversário usa para entregar e controlar o ataque, como domínios, IPs e contas de e-mail.
- **Victim:** o alvo, como organização, pessoa ou sistema.

Outras meta-características incluem timestamp, fase, resultado, direção, metodologia e recursos. Analistas **aprofundam a pesquisa** entre vértices: de um domínio malicioso (infraestrutura) a outras vítimas que o acessaram ou a outro malware (capacidade) que usou o mesmo servidor. O Diamond Model é adequado para inteligência de ameaças e para relacionar eventos em sequências de atividade.

### MITRE ATT&CK

**MITRE ATT&CK** é uma base pública de conhecimento sobre comportamentos de adversários, baseada em observações do mundo real. Organiza-se em:

- **Táticas:** objetivos do adversário, como Initial Access, Execution, Persistence, Privilege Escalation, Defense Evasion, Credential Access, Discovery, Lateral Movement, Collection, Command and Control, Exfiltration e Impact.
- **Técnicas e subtécnicas:** como os objetivos são alcançados, cada uma com um ID, por exemplo, **T1566 Phishing** e **T1059.001 PowerShell**.
- **Procedimentos:** exemplos específicos de como grupos e softwares usaram uma técnica.
- Dados sobre **grupos**, **software**, **mitigações** e **detecções**.

Há matrizes Enterprise (Windows, macOS, Linux, nuvem, rede, contêineres), Mobile e ICS. ATT&CK é muito mais detalhado que a Kill Chain e cobre bem o comportamento após o comprometimento.

### Comparação

| Framework | Estrutura | Ponto forte | Uso comum |
| --- | --- | --- | --- |
| Cyber Kill Chain | 7 etapas lineares | Simples, mostra pontos de interrupção precoce | Explicações executivas e planejamento de defesa |
| Diamond Model | 4 vértices por evento | Aprofundar relações entre eventos | Inteligência, atribuição e acompanhamento de campanhas |
| MITRE ATT&CK | Táticas, técnicas e procedimentos | Detalhado, IDs comuns e mapeamento de detecções | Engenharia de detecção, threat hunting, red/purple team e análise de lacunas |

### Metodologias de teste

Organizações também usam metodologias abertas de teste: **OSSTMM** (Open Source Security Testing Methodology Manual) para testes de segurança operacional e guias de teste **OWASP** para aplicações web. Equipes red e purple planejam com frequência exercícios com técnicas ATT&CK para relacionar resultados diretamente às detecções.

### Relação entre frameworks e inteligência de ameaças

Relatórios de ameaças incluem cada vez mais IDs de técnicas ATT&CK para cada campanha. Analistas podem comparar essas listas com o mapa de cobertura interno e buscar técnicas ainda não detectadas.

## Como funciona na prática

Mapeie o incidente da seguradora nas duas visões:

```text
Kill Chain stage        ATT&CK tactic / technique                     Evidence
Delivery                Initial Access / T1566.001 Spearphishing Attachment   Email gateway log
Exploitation            Execution / T1204.002 Malicious File                  User opened .docm
Installation            Execution / T1059.001 PowerShell (encoded command)    EDR process tree
C2                      Command and Control / T1071.001 Web Protocols         Proxy log to new domain
Actions (start)         Discovery / T1135 Network Share Discovery             SMB scanning in EDR
```

A equipe identifica estas lacunas:

- **Delivery:** o gateway permitiu documentos com macros vindos da internet. Ação: bloqueá-los ou executá-los em sandbox.
- **Execution:** PowerShell executou comandos codificados iniciados pelo Office. Ação: regra de redução da superfície de ataque que bloqueie processos filhos do Office e habilite logs do PowerShell.
- **C2:** o domínio tinha dois dias. Ação: bloquear no proxy domínios recém-registrados.
- **Detecção:** a descoberta de compartilhamentos foi detectada, mas tarde. Ação: gerar alertas mais cedo para enumeração SMB incomum.

Uma visão Diamond do mesmo evento relaciona o domínio C2 (infraestrutura) a relatos de dois outros clientes em um feed ISAC, sugerindo uma campanha contra o setor de seguros.

### Uso de ATT&CK para cobertura

Equipes muitas vezes criam um **mapa de cobertura**: listam as técnicas relevantes ao perfil de ameaça e marcam quais têm prevenção, detecção ou nenhuma proteção. Isso orienta o trabalho de detecção do próximo trimestre e o escopo dos exercícios purple team. Seja realista: não é possível cobrir todas as técnicas. Priorize as usadas pelos adversários mais prováveis.

Registre o mapeamento no relatório de incidente para que analistas futuros pesquisem ocorrências por ID de técnica e vejam quais controles falharam ou funcionaram.

Revise os mapeamentos anualmente.

### Exemplo resolvido: relatar evidências sem exagerar uma campanha

Um analista revisa o relato de um funcionário sobre um anexo suspeito. O gateway de e-mail armazenou a mensagem e o horário da entrega. A telemetria do endpoint mostra que o destinatário abriu um documento e que um processo do Office iniciou um interpretador de scripts. Os registros do proxy mostram uma conexão com um domínio nunca visto pela organização. O endpoint foi isolado antes que os analistas confirmassem qualquer acesso a arquivos além da estação local.

A Kill Chain oferece ao responsável pelo incidente uma sequência concisa: entrega, execução, tentativa de comunicação e contenção. Também direciona perguntas para possíveis interrupções anteriores. O gateway poderia ter retido o anexo? O controle do endpoint bloqueou o processo filho? A política do proxy impediu a conexão ou alertou sobre o novo destino? A equipe não deve afirmar etapas posteriores, como coleta ou exfiltração, quando as evidências disponíveis terminam na tentativa de conexão.

O ATT&CK fornece rótulos de comportamento para o relatório. A mensagem pode ser descrita pela técnica de phishing pertinente, e o comportamento observado do interpretador de scripts pode ser associado à técnica de execução aplicável se as evidências do processo derem suporte. A equipe registra os IDs das técnicas junto ao evento de origem e ao horário. Não associa um comportamento a uma técnica apenas por ser comum em relatórios de ameaças. O mapeamento deve ajudar outro analista a localizar as mesmas evidências e avaliar a detecção.

O Diamond Model ajuda a organizar possíveis relações do evento. A vítima é a estação de trabalho do funcionário. O script observado é uma evidência de capacidade, enquanto o domínio de destino é um possível indicador de infraestrutura. O adversário continua desconhecido. Os analistas podem pesquisar a telemetria interna autorizada e canais confiáveis de compartilhamento para localizar registros anteriores do domínio. Se outro evento contiver o mesmo indicador, isso pode apoiar uma relação, mas a infraestrutura compartilhada também pode ser reutilizada ou atribuída incorretamente. Preserve a fonte e o nível de confiança de cada pivô.

O relatório final usa uma linha do tempo, um mapeamento de frameworks e uma declaração clara de confiança. Lista ações confirmadas, controles que funcionaram, perguntas sem resposta e tarefas de acompanhamento. O SOC atribui uma tarefa para revisar o tratamento de e-mails, outra para validar a política de endpoint e uma terceira para verificar se o proxy gerou o alerta esperado. O relatório é útil à liderança porque descreve pontos de interrupção e aos engenheiros porque cada comportamento mapeado aponta para evidências que podem ser examinadas. Frameworks organizam o trabalho; não substituem as evidências.

:::predict A seguradora tem um alerta de e-mail, um registro de processo do endpoint e tráfego do proxy para um domínio novo, mas não há ligação confirmada entre o domínio e outro incidente. Qual framework deve orientar o relatório imediato do incidente?
Use ATT&CK para rotular os comportamentos observados e a Kill Chain para explicar a sequência e os possíveis pontos de interrupção. Mantenha o pivô de infraestrutura do Diamond Model como hipótese até que as evidências relacionem o domínio a outros eventos. Separe observações de inferências para que um framework útil não transforme correlação em atribuição.
:::

:::warning Erros comuns
- **Tratar a Kill Chain como completa.** Ela dá pouca atenção a ameaças internas e atividades após o comprometimento.
- **Mapear alertas para ATT&CK sem evidências.** Isso cria confiança falsa.
- **Buscar 100% de cobertura ATT&CK.** Priorize conforme a relevância das ameaças.
- **Usar frameworks somente em relatórios.** O valor está em planejar detecções e testes.
- **Ignorar os aprofundamentos do Diamond Model.** Isso pode ocultar atividades relacionadas.
:::

:::exam-lens Foco do exame
- Descreva as etapas da Cyber Kill Chain e onde as defesas podem interrompê-la.
- Explique os vértices do Diamond Model e como analistas investigam as relações entre eles.
- Use táticas e IDs de técnicas MITRE ATT&CK para descrever comportamentos.
- Escolha o framework adequado para uma tarefa e saiba que existem guias de teste OSSTMM e OWASP.
:::

## Resumo

- A Kill Chain mostra sete etapas e oportunidades iniciais para interromper ataques.
- Diamond Model relaciona adversário, capacidade, infraestrutura e vítima.
- ATT&CK fornece táticas e técnicas detalhadas com IDs compartilhados.
- Mapeie incidentes em frameworks para encontrar lacunas de controle.
- Use mapas de cobertura para planejar detecções e exercícios.
