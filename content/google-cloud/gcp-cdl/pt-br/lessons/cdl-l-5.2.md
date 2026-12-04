---
id: cdl-l-5.2
exam: gcp-cdl
lang: pt-br
title: "O Google como parte da sua equipe de segurança: defesa em profundidade, inteligência de ameaças e segurança de IA"
summary: "Como o Google Cloud protege cada camada da pilha de IA, o que Google Threat Intelligence, Security Command Center e Google Security Operations acrescentam, o valor da infraestrutura segura desde a concepção e ferramentas de segurança de IA como Gemini in Google Security Operations, AI Protection e Model Armor."
---

## Cenário

Uma startup de saúde tem três engenheiros de segurança e um ambiente Google Cloud em rápido crescimento. Está lançando um chatbot para pacientes construído com o Gemini, guarda prontuários que não podem vazar e recebe milhares de alertas de segurança por semana que ninguém tem tempo de ler. Depois de um quase incidente, quando um bucket de teste com dados de pacientes de amostra ficou público por um dia, o CISO escreve ao conselho: "Não podemos contratar uma equipe de segurança de 30 pessoas. Que partes do Google podem atuar como parte da nossa?"

## O que você precisa saber

### Defesa em profundidade

**Defesa em profundidade** significa muitas camadas de proteção, para que a falha de um controle não exponha tudo. O Google aplica isso do hardware às aplicações, e o guia do exame destaca que isso se estende a **todas as camadas da pilha de IA**:

- **Infraestrutura**: os datacenters, chips e redes que treinam e servem modelos.
- **Dados**: dados de treino, prompts e respostas, protegidos com criptografia, controle de acesso e DLP.
- **Modelos**: proteção contra adulteração, roubo e uso indevido.
- **Plataforma**: os serviços usados para construir e rodar IA, como a Gemini Enterprise Agent Platform, com IAM e logs.
- **Agentes**: controles sobre o que os agentes podem acessar e fazer, e filtragem de suas entradas e saídas.

### Seguro desde a concepção

O Google constrói e opera sua própria **infraestrutura central**: datacenters proprietários com segurança física em camadas, **servidores e equipamentos de rede feitos sob medida** e **hardware e software de segurança personalizados**, como o chip de segurança Titan, que ajuda a verificar que as máquinas iniciam apenas código confiável. Os clientes herdam essa base. Não precisam desenhar a segurança da cadeia de suprimentos de hardware, os controles de acesso físico nem a integridade da inicialização.

### Google Threat Intelligence

O **Google Threat Intelligence** dá às organizações uma visão proativa de quem está atacando, como e com quais ferramentas. Sua análise é alimentada por três fontes únicas:

- **A ampla visibilidade global do Google** sobre seus produtos e sua rede.
- **A experiência de resposta a incidentes na linha de frente da Mandiant**, obtida investigando violações reais.
- **Os dados colaborativos de detecção do VirusTotal** sobre arquivos, URLs e domínios maliciosos.

O valor de negócio é agir antes que um ataque aconteça, por exemplo bloqueando infraestrutura ligada a um grupo conhecido por atacar a área da saúde.

### Security Command Center

O **Security Command Center** ajuda as organizações a descobrir, priorizar e corrigir de forma proativa riscos de segurança e configurações incorretas em todo o ambiente Google Cloud. Ele encontra problemas como buckets públicos, concessões amplas demais no IAM, software vulnerável e atividade suspeita, e os ordena para que uma equipe pequena corrija primeiro o mais importante. O bucket de teste público teria aparecido como um achado de alta prioridade.

### Google Security Operations

O **Google Security Operations** é uma plataforma unificada de operações de segurança. Ele ingere grandes volumes de telemetria de segurança (logs de nuvem, endpoints, rede e sistemas de identidade), detecta ameaças e acelera a investigação e a resposta com recursos de SIEM e SOAR. Em vez de milhares de alertas desconectados, os analistas trabalham casos com os eventos relacionados já correlacionados.

### Ofertas de segurança assistidas por IA e focadas em IA

- **Gemini in Google Security Operations**: ajuda de IA para analistas, como buscar dados de segurança em linguagem natural, resumir casos e sugerir próximos passos. Uma equipe pequena trabalha mais rápido.
- **AI Protection**: ajuda as organizações a descobrir seus ativos de IA, avaliar os riscos a que estão expostos e proteger cargas de IA ao longo do ciclo de vida.
- **Model Armor**: filtra os prompts enviados aos modelos e as respostas que voltam, para detectar tentativas de injeção de prompt e jailbreak, conteúdo nocivo e vazamentos de dados sensíveis.

| Necessidade | Oferta do Google | Valor de negócio |
|---|---|---|
| Conhecer atacantes antes que ataquem | Google Threat Intelligence | Defesa proativa |
| Encontrar e corrigir configurações incorretas | Security Command Center | Menos violações por erro |
| Detectar e responder em todos os logs | Google Security Operations | Resposta mais rápida, menos ataques perdidos |
| Acelerar os analistas | Gemini in Google Security Operations | Mais trabalho feito com uma equipe pequena |
| Proteger cargas de IA | AI Protection | Visibilidade e controle sobre o risco de IA |
| Filtrar entradas e saídas de modelos | Model Armor | Chatbots e agentes mais seguros |

### Por que menos ferramentas, e conectadas, ajudam uma equipe pequena

Uma equipe de segurança pequena perde tempo alternando entre muitos consoles separados, cada um com seus próprios alertas. Quando achados de postura, inteligência de ameaças e dados de detecção se juntam, um achado pode ser comparado com atividade conhecida de atacantes e com eventos de log relacionados em um só lugar. Isso encurta o tempo entre o alerta e a decisão, que é a medida que mais importa quando há apenas três pessoas de plantão.

## Como funciona na prática

O CISO apresenta um plano em camadas ao conselho.

```text
Layer          Control                                    Tool
Infrastructure inherited secure-by-design platform        Google Cloud
Posture        continuous misconfiguration findings,      Security Command Center
               "public bucket" = critical, fix in 4 hours
Data           patient data classified and masked in      Sensitive Data Protection
               test environments
Model / agent  chatbot prompts and replies screened       Model Armor
               AI assets inventoried and assessed         AI Protection
Detection      cloud, endpoint and identity logs          Google Security Operations
               correlated into cases
Analysts       natural language search, case summaries    Gemini in Google SecOps
Intelligence   indicators tied to healthcare attackers    Google Threat Intelligence
```

### Uma semana depois

O Security Command Center sinaliza um novo bucket público em minutos, e o responsável o corrige no mesmo dia. Um testador tenta fazer o chatbot revelar dados de outro paciente; o Model Armor bloqueia o prompt. O Google Security Operations agrupa 4.000 alertas em doze casos, e o Gemini resume cada um, então os três engenheiros revisam os importantes antes do almoço.

### O que o Google faz e o que não faz

O Google fornece a plataforma, a inteligência e as ferramentas. A startup continua decidindo as políticas, corrigindo os achados e sendo dona de seus dados e acessos. Fazer do Google parte da equipe significa usar sua escala e experiência, não transferir a responsabilidade.

## Armadilhas comuns

- **Achar que um controle basta.** A defesa em profundidade assume que alguma camada vai falhar.
- **Confundir Security Command Center com Google Security Operations.** O primeiro gerencia postura e riscos no Google Cloud; o segundo detecta e responde a ameaças em muitas fontes de log.
- **Esquecer riscos específicos de IA.** Chatbots e agentes precisam de filtragem de entradas e saídas e de visibilidade dos ativos.
- **Ignorar o valor da inteligência.** Conhecer os métodos dos atacantes permite bloqueá-los antes.
- **Achar que a IA substitui os analistas.** O Gemini acelera os analistas; as pessoas continuam decidindo.

## Foco do exame

- Reconhecer como o Google protege cada camada da pilha de IA: infraestrutura, dados, modelos, plataforma e agentes.
- Citar as fontes por trás do Google Threat Intelligence: visibilidade do Google, Mandiant e VirusTotal.
- Explicar o valor do Security Command Center e de uma plataforma unificada de SecOps como o Google Security Operations.
- Descrever a infraestrutura segura desde a concepção e as ofertas de segurança de IA: Gemini in Google Security Operations, AI Protection e Model Armor.

## Resumo

- A defesa em profundidade empilha controles do hardware aos agentes.
- Os datacenters, servidores, rede e chips Titan próprios do Google formam uma base segura desde a concepção.
- O Google Threat Intelligence se apoia no Google, na Mandiant e no VirusTotal.
- O Security Command Center encontra e prioriza riscos e configurações incorretas.
- O Google Security Operations ingere telemetria e acelera a detecção e a resposta.
- Model Armor e AI Protection protegem cargas de IA; o Gemini ajuda os analistas.
