---
id: cdl-l-5.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: pt-br
title: "Fundamentos de segurança na nuvem: ameaças, segurança na nuvem versus local, a tríade CIA e criptografia"
summary: "Ameaças comuns e seu impacto no negócio, como as responsabilidades de segurança mudam na nuvem, controle, conformidade, confidencialidade, integridade e disponibilidade, termos-chave de segurança e criptografia em repouso, em trânsito e em uso."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["at rest"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in transit"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in use"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão de segurança antes de migrar receitas médicas
Uma rede de farmácias enfrentou dois dias parada por ransomware após um phishing. Antes de migrar para o Google Cloud, o conselho pergunta quais ameaças importam, como a responsabilidade é dividida e como os dados ficam protegidos em repouso, trânsito e uso.
:::

## Ameaças comuns na nuvem e seu impacto real no negócio

Ameaças incluem **DDoS**, **ransomware**, **cryptomining**, **malware**, **phishing**, **má configuração**, **terceiros inseguros**, **dano físico** e **ataques a LLM**. Na nuvem, o Google protege a infraestrutura física e gerenciada; **você** protege identidades, IAM, configurações, código e dados. Os pilares são **controle**, **conformidade**, **confidencialidade**, **integridade** e **disponibilidade** (tríada CIA).

| Estado | Onde está | Proteção no Google Cloud |
|---|---|---|
| **Em repouso** | Discos, Cloud Storage, BigQuery, Cloud SQL | **Criptografia padrão**; opcional **Cloud KMS (CMEK)** |
| **Em trânsito** | Tráfego em rede | **TLS** e criptografia interna automática |
| **Em uso** | Memória CPU/RAM em processamento | **Confidential Computing** em hardware |

```text
Risco                        Principal proteção do Google Cloud                Responsável
---------------------------  ------------------------------------------  -------------
Phishing -> ransomware       Verificação em 2 etapas, filtro de e-mail, recuperação de desastres  TI / SecOps
Bucket de armazenamento público  Org Policy bloqueia acesso público + SCC          Equipe de nuvem
Mineração de criptomoedas com chaves vazadas  Privilégio mínimo, sem chaves estáticas, orçamentos  Equipe de nuvem
DDoS no portal de pacientes  Cloud Armor na borda global do Google             Equipe de nuvem
Vazamento de dados de prescrição  Sensitive Data Protection + criptografia padrão  Responsável pelos dados
Desastre físico no datacenter  Alta disponibilidade multizona + backups entre regiões  Equipe de nuvem
Injeção de prompt no chatbot  Model Armor verifica prompts e respostas         Equipe de IA
```


## Segurança compartilhada, tríade CIA e termos essenciais

Avalie uma ameaça pelo que ela pode interromper, expor ou custar. Um ataque DDoS envia volume de solicitações a endpoints públicos e pode tornar o portal indisponível. Ransomware pode criptografar sistemas e dados, prolongar a recuperação e expor registros. Cryptomining usa credenciais ou capacidade de computação sem autorização, elevando a fatura e reduzindo o desempenho de aplicações legítimas.

Phishing tenta induzir uma pessoa a revelar credenciais ou executar um arquivo. Uma conta comprometida pode abrir caminho para ransomware ou acesso indevido. Malware pode roubar ou alterar informações. Uma regra IAM ampla ou um bucket público é uma má configuração que pode expor dados sem que um invasor precise quebrar a infraestrutura do fabricante. Um parceiro com controles fracos também pode servir como caminho para uma cadeia de suprimentos comprometida.

A segurança de IA precisa considerar prompt injection, exposição de dados e uso abusivo de agentes. Um pedido malicioso pode tentar fazer um chatbot revelar informação ou chamar uma ferramenta de forma inesperada. Controles de entrada, autorização de ferramentas e revisão humana para ações sensíveis reduzem risco, mas não garantem ausência de abuso.

## Protegendo dados nos três estados

Em um datacenter local, a organização protege o prédio, energia, switches, hypervisors, sistemas operacionais, aplicações, contas e dados. No Google Cloud, o fabricante protege instalações físicas, hardware, rede global e as partes gerenciadas do serviço. O cliente continua responsável por identidades, permissões IAM, configurações, código e governança de dados. A divisão exata depende do serviço usado.

Controles definidos por software podem ajudar a aplicar uma regra consistente a muitos projetos e gerar registros de auditoria. Mas a equipe do cliente ainda precisa decidir quais pessoas e workloads podem acessar dados, onde implantar recursos e como classificar informações. Um produto gerenciado reduz tarefas de infraestrutura, não transfere toda responsabilidade de segurança.

Cinco conceitos organizam a conversa. **Controle** trata de quem acessa recursos, onde os dados ficam e como as chaves são administradas. **Conformidade** trata de requisitos legais e padrões, sustentados por evidências. **Confidencialidade** limita leitura a entidades autorizadas. **Integridade** ajuda a preservar exatidão e impedir alteração indevida. **Disponibilidade** mantém os serviços acessíveis quando usuários autorizados precisam deles. Confidencialidade, integridade e disponibilidade formam a tríade CIA.

Outros termos importantes incluem DLP, que identifica e protege padrões de dados sensíveis; acesso privilegiado, que exige controle reforçado; privilégio mínimo, que concede somente acesso necessário; e zero trust, que avalia identidade e contexto em cada solicitação. Segurança por padrão ativa proteções automaticamente. Postura de segurança descreve o estado atual dos controles e da configuração. Resiliência cibernética mede a capacidade de detectar, conter e recuperar de um incidente.

## Traduzindo o mapa de riscos da rede de farmácias

Dados em repouso ficam em discos, Cloud Storage, BigQuery ou Cloud SQL. O Google Cloud criptografa dados em repouso por padrão. Em alguns cenários, o cliente também pode optar por chaves gerenciadas pelo cliente no Cloud KMS, chamadas CMEK, para obter controle adicional do ciclo de vida das chaves.

Dados em trânsito cruzam uma rede entre usuário, aplicação ou serviços. TLS protege conexões como HTTPS, mas a equipe precisa verificar cada trecho do caminho. Uma conexão HTTPS externa não prova que a ligação do balanceador até o backend está configurada como desejado. Registre protocolo, endpoint, certificado e dono de cada conexão.

Dados em uso estão carregados em memória enquanto são processados. Confidential Computing usa proteções de hardware em VMs compatíveis para ajudar a manter a memória privada durante a computação. Isso trata um risco diferente da criptografia em disco ou da proteção de rede.

| Estado dos dados | Onde ocorre | Proteção relevante |
|---|---|---|
| **Em repouso** | Disco persistente, Cloud Storage, BigQuery e Cloud SQL | Criptografia padrão e CMEK opcional |
| **Em trânsito** | Entre usuários, aplicações e serviços | TLS e controles de cada conexão |
| **Em uso** | Memória CPU/RAM durante o processamento | Confidential Computing em VMs compatíveis |

## Transformando conceitos de segurança em hábitos operacionais

Phishing pode ser reduzido com verificação em duas etapas, filtros de e-mail e treinamento, enquanto plano de recuperação trata o impacto de ransomware. Organization Policies e SCC ajudam a impedir ou localizar buckets públicos. Privilégio mínimo, ausência de chaves estáticas desnecessárias e alertas de Billing ajudam a responder a uso anormal de computação. Cloud Armor pode reduzir ataques DDoS ao portal. Sensitive Data Protection apoia descoberta e proteção de dados pessoais. Redundância por zonas e backups testados tratam falhas físicas. Model Armor pode inspecionar prompts e respostas em workloads compatíveis.

Esses controles têm donos diferentes. TI e SecOps tratam contas e resposta a ameaças. A equipe de nuvem cuida de políticas e recursos. Responsáveis pelos dados definem classificação e acesso. A equipe de IA controla ferramentas e dados ligados ao chatbot. Uma matriz RACI deixa claro quem age antes de um incidente.

## Equilibrando controle, conformidade e resiliência cibernética

Use Organization Policies para bloquear recursos públicos ou restringir regiões quando isso corresponder às regras do negócio. Para dados regulados, defina quais chaves são gerenciadas pelo Google e quais precisam de CMEK ou EKM. Proteja service accounts com escopo mínimo, evite chaves JSON de longa duração em laptops e imponha 2-Step Verification. Alertas de Cloud Billing podem indicar um aumento atípico antes que ele vire surpresa na fatura mensal.

Trate prompts e documentos recuperados por um sistema generativo como entradas não confiáveis. Restrinja os escopos de API dos agentes. Analise as solicitações e saídas com controles adequados e exija confirmação humana quando uma ação puder alterar registros de pacientes. Não permita que uma permissão ampla no sistema de arquivos seja concedida apenas porque uma aplicação usa IA.


Segurança não significa prometer que nenhum ataque ocorrerá. Resiliência significa detectar anomalias cedo, conter identidades comprometidas, manter backups apropriados e restaurar serviços essenciais dentro dos objetivos combinados. Backups imutáveis e entre regiões podem apoiar a recuperação, mas precisam ser separados, protegidos e testados.

Uma matriz de responsabilidades executiva reduz ambiguidades. Verifique anualmente se equipes revisam IAM, desenvolvedores examinam dependências, donos classificam dados e gestores patrocinam exercícios de phishing e restauração. Documente padrões de criptografia e rotação de chaves. Revise achados SCC e conduza simulações de recuperação para que os controles descritos também funcionem na prática.

:::predict Um projeto exige proteger dados inclusive enquanto estão sendo processados na RAM. Qual recurso atende?
**Confidential Computing**, que criptografa **dados em uso** via hardware.
:::

:::warning Criptografia padrão não fecha bucket público
Proteja IAM com **privilégio mínimo**, **Organization Policies** e **Security Command Center**.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-5.1
Reconheça **ameaças**, **responsabilidade compartilhada**, **tríada CIA** e **criptografia em repouso, trânsito e uso**.
:::
