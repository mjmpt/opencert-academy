---
id: cdl-l-5.1
exam: gcp-cdl
lang: pt-br
title: "Fundamentos de segurança na nuvem: ameaças, segurança na nuvem versus local, a tríade CIA e criptografia"
summary: "Ameaças comuns e seu impacto no negócio, como as responsabilidades de segurança mudam na nuvem, controle, conformidade, confidencialidade, integridade e disponibilidade, termos-chave de segurança e criptografia em repouso, em trânsito e em uso."
---

## Cenário

Uma rede regional de farmácias está movendo seu sistema de receitas para o Google Cloud. No ano passado, um e-mail de phishing levou a um ransomware em um PC de loja, e as farmácias ficaram fechadas por dois dias. O conselho agora faz três perguntas ao novo CISO antes de aprovar a mudança: "Que ameaças enfrentamos de verdade? A nuvem é mais segura ou mais arriscada que a nossa sala de servidores? E como os dados dos clientes são protegidos quando são armazenados, enviados e usados?"

## O que você precisa saber

### Ameaças e seu impacto no negócio

O guia do exame lista ameaças que um líder de nuvem deve reconhecer. Para cada uma, pense no efeito sobre o negócio, não só no técnico.

| Ameaça | O que é | Impacto no negócio |
|---|---|---|
| DDoS | Inunda um serviço com tráfego para que usuários reais não consigam acessá-lo | Vendas perdidas, indisponibilidade, dano à reputação |
| Ransomware | Malware que criptografa dados e exige pagamento | Paralisação, resgate, perda de dados |
| Cryptomining | Atacantes usam sua computação para minerar criptomoedas | Contas enormes e inesperadas, sistemas mais lentos |
| Malware e vírus | Software malicioso que rouba, danifica ou espiona | Roubo de dados, fraude, custo de limpeza |
| Phishing | Mensagens falsas enganam pessoas para entregar credenciais ou executar malware | Tomada de contas, porta de entrada para ransomware |
| Configuração incorreta | Configurações que expõem recursos, como um bucket de armazenamento público | Vazamento de dados, multas |
| Sistemas de terceiros sem proteção | O sistema fraco de um fornecedor vira sua porta de entrada | Violação pela cadeia de suprimentos |
| Dano físico | Incêndio, inundação ou roubo que afeta o hardware | Indisponibilidade, perda de dados |
| Ataques a LLMs | Injeção de prompt, vazamento de dados ou uso indevido de modelos de IA | Respostas de IA erradas ou nocivas, dados expostos |

Muitas violações na nuvem vêm de configurações incorretas e credenciais roubadas, não da quebra da infraestrutura do provedor.

### Segurança na nuvem versus segurança local

No local, a organização é responsável por tudo: prédios, hardware, redes, sistemas operacionais, aplicações, dados e pessoas. Na nuvem, a responsabilidade é **compartilhada**. O provedor protege a infraestrutura subjacente (datacenters, hardware, a rede global e os serviços que opera). O cliente protege o que coloca na nuvem e como configura: identidades e acessos, dados, código das aplicações e configurações dos serviços.

A nuvem também muda as ferramentas. Os controles são definidos em software, podem ser aplicados de forma consistente a todos os projetos e são registrados em log por padrão. O provedor emprega grandes equipes de segurança e aplica patches na infraestrutura continuamente. O outro lado é que uma única configuração errada pode expor dados à internet, então a disciplina de configuração importa mais.

### Controle, conformidade e a tríade CIA

O guia lista cinco ideias que definem um modelo de segurança na nuvem:

- **Controle**: a organização decide quem acessa o quê, onde os dados ficam e como as chaves são gerenciadas.
- **Conformidade (compliance)**: cumprir leis, regulamentos e normas, como regras de privacidade em saúde para receitas, e conseguir comprovar isso.
- **Confidencialidade**: apenas pessoas e sistemas autorizados podem ler os dados.
- **Integridade**: os dados estão corretos e não foram alterados sem autorização. A dose de uma receita não pode ser alterada.
- **Disponibilidade**: sistemas e dados podem ser usados quando necessário. Uma farmácia não consegue aviar receitas durante uma indisponibilidade.

Confidencialidade, integridade e disponibilidade juntas formam a **tríade CIA**.

### Termos-chave

- **Prevenção contra perda de dados (DLP)**: descobrir, classificar e proteger dados sensíveis para que não vazem. O Sensitive Data Protection do Google Cloud faz isso.
- **Acesso privilegiado**: contas com direitos poderosos, como administradores. Precisam da proteção mais forte e do monitoramento mais próximo.
- **Privilégio mínimo**: dar a cada pessoa ou serviço apenas o acesso necessário para sua tarefa, e nada mais.
- **Arquitetura zero trust**: nunca confiar em uma requisição só porque vem de dentro da rede; verificar identidade, dispositivo e contexto em cada requisição.
- **Segurança por padrão**: produtos vêm com configurações seguras já ativadas, como criptografia, para que os clientes fiquem protegidos sem passos extras.
- **Postura de segurança**: a situação geral de segurança de uma organização, incluindo controles, configurações e riscos conhecidos.
- **Resiliência cibernética**: a capacidade de continuar operando e se recuperar rápido durante e depois de um ataque.
- **Firewall**: um controle que permite ou bloqueia tráfego de rede com base em regras.
- **Criptografia** transforma dados legíveis (texto claro) em texto cifrado ilegível usando uma chave. A **descriptografia** reverte isso com a chave certa.

### Criptografia em três estados

- **Em repouso**: dados guardados em disco ou em um banco de dados. O Google Cloud criptografa os dados dos clientes em repouso por padrão, sem nenhuma ação necessária. Os clientes também podem gerenciar as próprias chaves, por exemplo com o Cloud Key Management Service.
- **Em trânsito**: dados que se movem por uma rede. O Google criptografa e autentica dados em trânsito em uma ou mais camadas de rede quando eles saem de limites físicos controlados pelo Google, e usa TLS para o tráfego até os serviços do Google.
- **Em uso**: dados sendo processados em memória. O **Confidential Computing** mantém os dados criptografados mesmo durante o processamento, usando proteção baseada em hardware, para que nem o host consiga lê-los.

| Estado | Exemplo | Proteção no Google Cloud |
|---|---|---|
| Em repouso | Registros de receitas no Cloud SQL | Criptografia em repouso por padrão; chaves gerenciadas pelo cliente opcionais |
| Em trânsito | App da loja enviando uma receita | TLS e criptografia em trânsito do Google |
| Em uso | Job de analytics processando registros | Confidential Computing |

## Como funciona na prática

O CISO responde ao conselho com um mapa de riscos de uma página.

```text
Risk                        Control                                   Owner
Phishing -> ransomware      2-step verification for all staff,        IT
                            email filtering, backups kept separately
Misconfigured bucket        org policy: block public access;          Cloud team
                            Security Command Center findings reviewed
Cryptomining on stolen keys least privilege, no long-lived keys,      Cloud team
                            budget alerts on sudden spend
DDoS on the patient portal  Cloud Armor at the edge                   Cloud team
Data leak of prescriptions  Sensitive Data Protection scans,          Data owner
                            encryption at rest (default)
Physical damage             multi-zone deployment, backups in         Cloud team
                            another region
Prompt injection (chatbot)  Model Armor screening prompts and output  AI team
```

### A nuvem é mais segura?

A resposta do CISO é honesta: a infraestrutura do provedor é mais bem protegida que a sala de servidores da farmácia, e a criptografia vem ativada por padrão. A farmácia continua dona das identidades, dos acessos e das configurações. A mudança é mais segura se essas tarefas do cliente forem bem feitas, e mais arriscada se forem ignoradas.

### Aplicando a tríade CIA

Para receitas, a integridade é crítica: uma dose alterada pode prejudicar um paciente. Os logs de auditoria registram cada alteração, e apenas farmacêuticos podem gravar registros. A disponibilidade também é crítica: o sistema roda em várias zonas. A confidencialidade é protegida por criptografia e privilégio mínimo.

## Armadilhas comuns

- **Achar que o provedor protege tudo.** Os clientes continuam donos de identidades, acessos, dados e configurações.
- **Ignorar configurações incorretas.** Elas estão entre as causas mais comuns de violações na nuvem.
- **Confundir integridade com confidencialidade.** Confidencialidade é sobre quem pode ler; integridade é sobre se os dados foram alterados.
- **Esquecer os dados em uso.** Criptografia em repouso e em trânsito não protege dados na memória; o Confidential Computing protege.
- **Tratar zero trust como um produto.** É uma abordagem: verificar toda requisição, toda vez.
- **Deixar a IA fora do modelo de ameaças.** Chatbots e agentes acrescentam riscos como a injeção de prompt.

## Foco do exame

- Reconhecer ameaças comuns, incluindo ataques a LLMs, e seu impacto no negócio.
- Explicar como a responsabilidade de segurança difere entre nuvem e ambiente local.
- Definir controle, conformidade, confidencialidade, integridade e disponibilidade.
- Definir DLP, acesso privilegiado, privilégio mínimo, zero trust, segurança por padrão, postura, resiliência, firewall e criptografia.
- Explicar a criptografia em repouso, em trânsito e em uso.

## Resumo

- As ameaças vão de DDoS e ransomware a configurações incorretas e ataques a LLMs.
- Na nuvem, o provedor protege a infraestrutura; o cliente protege seus dados, acessos e configurações.
- A tríade CIA: confidencialidade, integridade, disponibilidade; mais controle e conformidade.
- Privilégio mínimo e zero trust limitam o que um atacante consegue alcançar.
- O Google Cloud criptografa dados em repouso por padrão e protege dados em trânsito.
- O Confidential Computing protege os dados enquanto são processados.
