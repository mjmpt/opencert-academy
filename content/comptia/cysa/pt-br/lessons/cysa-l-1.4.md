---
id: cysa-l-1.4
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.4
lang: pt-br
title: Inteligência de ameaças e threat hunting
summary: Tipos de agentes de ameaça, fontes de inteligência e níveis de confiança, comunidades de compartilhamento e como funciona uma busca baseada
  em hipótese.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/150/final
  title: SP 800-150, Guide to Cyber Threat Information Sharing (NIST)
  checked: 2026-11-23
  expect:
  - cyber threat information sharing
- url: https://csrc.nist.gov/glossary/term/threat_intelligence
  title: Threat intelligence (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - threat
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-23
  expect:
  - tactics
- url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
  title: Indicator of compromise (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - indicator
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
Um boletim de um CERT nacional informa que um afiliado de ransomware está atacando hospitais regionais por meio de uma falha em um equipamento VPN e lista doze endereços IP e três hashes de arquivos. Você trabalha para um grupo regional de hospitais. Seu gerente pergunta: “Estamos incluídos nesse boletim?” e “Como sabemos o que fazer com essas informações?”. Inteligência de ameaças só é útil quando muda uma decisão. Esta lição explica o que é inteligência, de onde vem, como é avaliada e compartilhada e como prepara a busca da próxima lição.
:::

## O que você precisa saber

### Tipos de inteligência

Inteligência é informação coletada, processada e analisada para apoiar uma decisão. Há níveis diferentes para públicos diferentes.

| Nível | Público | Conteúdo comum | Prazo de validade |
| --- | --- | --- | --- |
| Estratégico | Executivos, conselho | Quem ataca o setor, tendências, riscos para o negócio | Meses a anos |
| Operacional | Líderes do SOC, gerentes de resposta a incidentes | Detalhes da campanha, objetivos e cronograma do adversário | Semanas a meses |
| Tático | Analistas, equipes de busca | Técnicas, procedimentos e ferramentas do adversário | Meses |
| Técnico | Engenheiros de detecção | Endereços IP, domínios, hashes e URLs (IOCs) | Horas a dias |

Indicadores técnicos envelhecem mais rápido. Um invasor muda um endereço IP em minutos. Uma técnica, como usar PowerShell para baixar uma carga útil, é muito mais custosa de alterar. Por isso, equipes maduras preferem detecções comportamentais a listas de indicadores.

### Fontes

- **Fontes abertas (OSINT).** Blogs de fabricantes, relatórios de pesquisadores, redes sociais, sites de publicação de dados e informações públicas sobre violações.
- **Governo e CERTs nacionais.** Por exemplo, avisos da CISA e seu catálogo Known Exploited Vulnerabilities.
- **Comunidades de compartilhamento de informações.** ISACs e ISAOs do setor permitem que organizações compartilhem o que observam em ambientes semelhantes.
- **Feeds e provedores comerciais.** Curados e muitas vezes acompanhados de contexto e níveis de confiança.
- **Telemetria interna.** Alertas, registros de incidentes e honeypots da própria organização são fontes altamente relevantes.
- **Dark web e fóruns fechados.** Podem revelar credenciais vazadas e venda de acesso, mas a coleta e o tratamento exigem cuidado.

### Qualidade e tratamento

- **Confiança e confiabilidade.** Avalie separadamente quanto você confia na fonte e na informação. Uma fonte confiável também pode transmitir um palpite incorreto.
- **Atualidade e relevância.** Um indicador de uma ameaça que ataca outro setor ou um produto que você não usa tem baixa prioridade.
- **Traffic Light Protocol (TLP).** Conjunto de rótulos, como TLP:RED, AMBER, GREEN e CLEAR, que informa ao destinatário até onde um documento pode ser compartilhado. Respeite o rótulo.
- **Padrões de compartilhamento.** STIX descreve objetos de inteligência e TAXII os transporta entre sistemas. O NIST SP 800-150, Guide to Cyber Threat Information Sharing, aborda como estabelecer relações de compartilhamento, incluindo aspectos legais e de confiança.
- **Plataforma de inteligência de ameaças (TIP).** Coleta feeds, remove duplicatas, atribui pontuações e envia indicadores ao SIEM, EDR e firewalls.

### Ciclo de inteligência

1. **Requisitos.** Que decisões precisam de apoio? “Quais grupos de ransomware atacam o setor de saúde na nossa região?”
2. **Coleta.** Reúna dados das fontes acima.
3. **Processamento.** Normalize formatos, remova duplicatas e traduza.
4. **Análise.** Avalie relevância, confiança e implicações.
5. **Disseminação.** Entregue a informação no formato adequado a cada público.
6. **Feedback.** A informação ajudou? Ajuste os requisitos.

### Frameworks para estruturar inteligência

O MITRE ATT&CK cataloga táticas e técnicas de adversários observadas em ataques reais e oferece um vocabulário comum. Táticas são os objetivos, como Initial Access, Execution e Persistence. Técnicas são as formas de alcançá-los. Relatórios de ameaças citam cada vez mais IDs de técnicas, como T1566 para Phishing, permitindo compará-los com a cobertura das suas detecções.

## Como funciona na prática

Faça a triagem do boletim em quatro etapas.

**1. Determine a relevância.** Você usa o equipamento VPN mencionado? Consulte o inventário de ativos.

```text
index=assets product="*vpn*" vendor="ExampleNet"
| stats values(version) by host
```

Há dois gateways em uma versão afetada. A relevância é alta.

**2. Pesquise indicadores em dados históricos.** Inteligência serve tanto para análise retrospectiva quanto para previsão. Pesquise os doze IPs e três hashes em 90 dias de logs.

```text
index=fw OR index=vpn earliest=-90d
  (dest_ip IN (203.0.113.10, 203.0.113.11, 198.51.100.77) OR src_ip IN (203.0.113.10, 203.0.113.11, 198.51.100.77))
| stats count min(_time) as first max(_time) as last by src_ip dest_ip
```

Uma ocorrência: 198.51.100.77 se autenticou na VPN há 19 dias. É uma pista que justifica abrir um incidente agora. Pode ser coincidência ou comprometimento, mas corresponde à campanha.

**3. Extraia comportamentos.** O relatório descreve o uso de uma ferramenta legítima de acesso remoto, a criação de um administrador local e a exclusão de cópias de sombra. São TTPs. Transforme-os em detecções: novo administrador local criado até uma hora após um login VPN, execução de `vssadmin delete shadows` por um processo que não seja de backup e instalação de ferramenta de gerenciamento remoto não aprovada.

**4. Distribua e ajuste.** Carregue os IOCs técnicos em uma watchlist do SIEM e na lista de bloqueio do firewall, com prazo de validade de 30 dias. Registre a fonte e o nível de confiança e agende uma revisão. Não bloqueie um endereço CDN compartilhado só porque um feed o listou uma vez.

### Avaliação de um feed

| Pergunta | Bom sinal | Sinal de alerta |
| --- | --- | --- |
| Quem produziu o feed? | Fabricante ou CERT conhecido, com metodologia | Lista anônima |
| Qual é a idade dos indicadores? | Datados e expirados | Nunca expiram |
| Há contexto? | Campanha, TTPs, confiança | Lista de IPs sem detalhes |
| Qual é a taxa de falsos positivos? | Testada nos seus logs | Resultados em seu CDN e provedor de nuvem |
| Há regras de compartilhamento? | Rótulo TLP | Nenhuma |

:::predict Um boletim do CERT cita uma versão de appliance VPN encontrada no inventário de ativos, e um dos endereços listados aparece em um log de autenticação de 19 dias atrás. O que o analista deve concluir e fazer primeiro?
O boletim é relevante e a correspondência no log é uma pista, não prova de comprometimento. Abra um caso, preserve o evento e os registros VPN próximos, valide o endereço e o horário e verifique se a conta e a origem correspondem a uma conexão aprovada. Pesquise a telemetria de autenticação e endpoint do mesmo período. Registre a fonte, o nível de confiança e quaisquer limites de cobertura dos logs. Se surgirem atividades corroborantes, siga o processo de resposta a incidentes. Caso contrário, mantenha a correspondência como observação investigada e continue o monitoramento. Não trate todo endereço listado como adversário confirmado nem bloqueie um endereço de serviço compartilhado sem verificar sua função e seu impacto. Defina a expiração dos controles temporários de indicadores e revise-os à luz de informações de inteligência atualizadas.
:::

:::warning Erros comuns
- **Tratar listas de IOCs como inteligência.** Uma lista de IPs é um conjunto de dados. Inteligência relaciona esses dados a uma ameaça, um nível de confiança e uma decisão.
- **Bloquear sem prazo de validade.** Indicadores perdem validade e endereços são atribuídos novamente. Bloqueios antigos interrompem o tráfego de negócio.
- **Ignorar o rótulo de compartilhamento.** Enviar material TLP:RED a um fabricante quebra a confiança e pode encerrar o acesso aos feeds.
- **Olhar somente para o futuro.** O comprometimento pode ter ocorrido antes da publicação do boletim. Pesquise o histórico.
- **Coletar sem requisitos.** Um feed que ninguém solicitou sobrecarrega os analistas com alertas irrelevantes.
- **Aceitar rótulos de alta confiança sem verificar.** Teste uma amostra dos indicadores na própria telemetria.
:::

:::exam-lens Foco do exame
- Diferencie inteligência estratégica, operacional, tática e técnica pelo público e pelo conteúdo.
- Avalie uma fonte quanto à confiabilidade, atualidade e relevância.
- Explique mecanismos e restrições de compartilhamento, como TLP, STIX, TAXII e ISACs.
- Transforme um relatório em ações: pesquisar dados históricos, adicionar detecções, atualizar bloqueios e informar as partes interessadas.
- Descreva o ciclo de inteligência e o papel do feedback.
:::

## Resumo

- A inteligência apoia decisões; indicadores brutos, por si sós, não.
- Inteligência baseada em comportamento e TTPs dura mais que endereços IP e hashes.
- Avalie a confiabilidade da fonte e a confiança da informação, e respeite o TLP.
- Pesquise sempre a telemetria histórica quando encontrar novos indicadores.
- Defina prazo e revisão para bloqueios e incorpore os aprendizados aos requisitos.
