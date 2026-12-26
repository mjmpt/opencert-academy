---
id: cysa-l-1.3
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.3
lang: pt-br
title: Ferramentas para identificar atividade maliciosa
summary: Captura de pacotes, dados de fluxo, SIEM, SOAR, EDR, sandbox, serviços de reputação e análise de cabeçalhos de e-mail, e quando usar
  cada um.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/security_orchestration_automation_and_response
  title: Security orchestration, automation, and response (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - orchestration
- url: https://csrc.nist.gov/glossary/term/endpoint_detection_and_response
  title: Endpoint detection and response (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - endpoint
- url: https://csrc.nist.gov/glossary/term/sandbox
  title: Sandbox (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - sandbox
- url: https://www.rfc-editor.org/rfc/rfc7011
  title: RFC 7011, IP Flow Information Export (IPFIX) protocol
  checked: 2026-11-23
  expect:
  - ipfix
- url: https://www.rfc-editor.org/rfc/rfc7489
  title: RFC 7489, Domain-based Message Authentication, Reporting, and Conformance (DMARC)
  checked: 2026-11-23
  expect:
  - dmarc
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
O SOC recebe um alerta sobre um anexo suspeito relatado por um usuário. Na mesma hora, a equipe de DNS vê consultas a um domínio registrado há dois dias, e a equipe de rede tem uma captura de pacotes feita em uma porta espelhada do switch. Três analistas escolhem três ferramentas diferentes. Um bom analista escolhe a ferramenta conforme a pergunta, não por familiaridade. Esta lição organiza as principais famílias de ferramentas: que pergunta cada uma responde, o que não consegue revelar e como elas se complementam.
:::

## O que você precisa saber

### Análise de pacotes e fluxos

- **Captura de pacotes (PCAP).** Registra o conteúdo completo do tráfego. Ferramentas: Wireshark (gráfica), tcpdump e tshark (linha de comando). É adequada para examinar detalhes do protocolo, inspecionar cargas úteis e demonstrar o que passou pela rede. Custa caro para armazenar e não revela cargas criptografadas sem as chaves.
- **Dados de fluxo.** NetFlow, IPFIX (definido pelo RFC 7011) e sFlow resumem as comunicações: origem, destino, portas, bytes, pacotes e horários. Não incluem cargas úteis, mas são baratos, podem ser retidos por mais tempo e servem para investigar beaconing, volume de exfiltração e movimentação lateral.
- **NIDS e IPS de rede.** Suricata e Snort correspondem assinaturas e anomalias de protocolo no tráfego. Zeek, anteriormente chamado Bro, produz logs estruturados de conexões, DNS, HTTP e TLS. Zeek ajuda na busca de ameaças porque cada conexão vira uma linha pesquisável.

Um filtro curto de captura e um filtro de exibição do Wireshark, lado a lado:

```text
tcpdump -i eth0 -w case417.pcap host 10.20.14.37 and port 443
tshark -r case417.pcap -Y "dns.qry.name contains \"parcel-track\"" -T fields -e frame.time -e ip.src -e dns.qry.name
```

### Ferramentas de endpoint e host

- **EDR e XDR.** O EDR registra inícios de processos, atividade de arquivos e do registro e conexões de rede, além de permitir isolar um host remotamente. XDR amplia esse escopo para e-mail, identidade e nuvem. O glossário do NIST descreve EDR como ferramentas que registram e armazenam comportamentos no endpoint e analisam os dados para detectar atividades suspeitas.
- **Antivírus e antimalware.** Detectam assinaturas e heurísticas. São necessários, mas não suficientes.
- **Sysmon.** Driver gratuito da Microsoft que acrescenta eventos detalhados de processos, rede, carregamento de imagens e DNS aos logs do Windows.
- **Ferramentas de perícia de memória e disco** para investigações mais profundas, como Volatility para imagens de memória e Autopsy para imagens de disco.

### Ferramentas de e-mail e web

- **Gateways seguros de e-mail** atribuem pontuação às mensagens, executam anexos em sandbox e reescrevem links.
- **Análise de cabeçalhos** manual ou com ferramenta revela o caminho real de envio e os resultados de SPF, DKIM e DMARC (o RFC 7489 descreve DMARC).
- **Proxies web e secure web gateways** registram URLs, categorias e downloads.

### Análise e enriquecimento

- **Sandboxes.** Sandbox é um ambiente isolado em que um arquivo suspeito é executado para que seu comportamento seja observado: arquivos criados, alterações no registro e chamadas de rede. Há técnicas de evasão, como longas pausas e verificações de hardware virtual. Portanto, um resultado limpo não prova que o arquivo é seguro.
- **Consultas de hash e reputação.** Calcule o SHA-256 e consulte serviços de inteligência de ameaças. Um arquivo que ninguém viu antes também é um sinal.
- **WHOIS e DNS passivo.** Informam a data de registro, o registrador e resoluções históricas de um domínio. Domínios com menos de um mês merecem atenção.
- **Serviços de análise de URL e arquivos** na sua plataforma TIP ou em serviços abertos.

### SIEM e SOAR

Um SIEM agrega logs, normaliza dados e executa buscas de correlação. Uma plataforma SOAR (glossário NIST: orquestração, automação e resposta de segurança) executa playbooks que reúnem contexto e tomam ações: enriquecer um IP, consultar o EDR, abrir um chamado e bloquear um URL. Juntas, essas ferramentas ajudam uma equipe pequena a lidar com milhares de alertas.

## Como funciona na prática

Investigue os três indícios usando a ferramenta adequada para cada um.

**1. O anexo.** Calcule o hash e envie o arquivo para a sandbox.

```text
$ sha256sum invoice_4471.xlsm
9b74c9897bac770ffc029102a200c5de3a1ffb5a1f1a6c4c5d4a1e0f0c2b3a77  invoice_4471.xlsm
$ olevba invoice_4471.xlsm | grep -i -E "AutoOpen|Shell|powershell|URLDownloadToFile"
AutoOpen   | Runs when the document is opened
Shell      | May run an executable file or a system command
```

O relatório da sandbox mostra `winword.exe` iniciando `powershell.exe`, uma conexão com `parcel-track.example` e um arquivo criado em `%TEMP%`. Veredito: malicioso.

**2. A pista de DNS.** Consulte o DNS passivo e os logs do resolvedor da organização.

```text
index=dns query="*.parcel-track.example" earliest=-2d
| stats count dc(src_ip) as hosts values(src_ip) as sources by query
```

Quatro hosts internos consultaram o domínio. O WHOIS informa que ele foi criado há 48 horas.

**3. A captura de pacotes.** Abra o PCAP filtrado para o primeiro host infectado e acompanhe o fluxo TCP do download HTTP. Confirme que o hash da carga corresponde ao arquivo criado pela sandbox. A captura também mostra um handshake TLS com certificado autoassinado e subject `localhost`, sinal comum de infraestrutura de malware.

**4. Contenha e amplie a resposta.** Use o EDR para isolar os quatro hosts e um playbook SOAR para bloquear o domínio no proxy e no resolvedor DNS, abrir um chamado e notificar os responsáveis. O playbook registra cada etapa e constrói a trilha de evidências durante a execução.

### Como escolher a ferramenta

| Pergunta | Melhor ferramenta | Limitação |
| --- | --- | --- |
| Esse beacon é regular? | Dados de fluxo ou log de conexões do Zeek | Não inclui carga útil |
| O que havia no download? | PCAP, log do proxy com hash do arquivo | Tráfego criptografado fica opaco |
| O que o processo fez no host? | EDR, Sysmon | Depende do que o sensor registra |
| O que esse arquivo faz? | Sandbox, análise estática | Pode haver evasão |
| Esse domínio é novo ou conhecido como malicioso? | WHOIS, DNS passivo, feed de inteligência | Infraestrutura nova não tem histórico |
| Quantos hosts foram afetados? | Pesquisa no SIEM | Depende da cobertura dos logs |
| Como agir rapidamente em escala? | Playbook SOAR | Playbooks ruins automatizam erros |

### Exemplo resolvido: selecionar ferramentas e controlar a resposta

Um analista recebe um anexo suspeito e uma informação de que vários usuários o abriram. Primeiro, calcule e registre o hash do arquivo a partir da cópia preservada. A inspeção estática pode identificar características do documento sem executá-lo. Se for necessário analisar o comportamento, envie-o a um sandbox isolado aprovado para essa finalidade e registre o identificador e o horário do relatório. Depois, consulte os logs do resolvedor para o domínio e compare os resultados com os registros de processos dos endpoints. O DNS informa quais hosts consultaram o nome; o EDR ajuda a determinar qual processo fez a solicitação e o que ocorreu no host. Uma captura de pacotes pode acrescentar detalhes se existir para o intervalo relevante, mas o conteúdo criptografado ainda pode não estar disponível. Antes de pedir ao SOAR que bloqueie um domínio ou isole sistemas, valide o indicador e identifique possíveis impactos nos negócios. Um endereço de hospedagem compartilhada pode atender serviços sem relação entre si. Exija que o playbook registre as evidências, a lista de alvos, a aprovação e o resultado da ação. Se um sensor tiver uma lacuna, informe esse limite ao comunicar o número de hosts afetados. Cada ferramenta escolhida deve responder a uma pergunta definida e deixar um registro reproduzível.

:::predict Evidência: um sandbox observou um documento iniciar o PowerShell e contatar um domínio novo, os registros do resolvedor mostram quatro hosts internos consultando esse domínio e o hash de um arquivo de endpoint corresponde ao artefato do sandbox. Qual é a próxima decisão operacional?
Confirme os quatro hosts e as evidências no EDR e no SIEM; depois use o processo de resposta aprovado para isolamento e bloqueio delimitado. Peça a uma pessoa que revise qualquer ação automatizada de alto impacto. As evidências correspondentes sustentam um incidente compartilhado e mantêm um histórico de ações verificável.
:::

:::warning Erros comuns
- **Usar PCAP quando dados de fluxo bastam.** Captura completa consome armazenamento. Comece por fluxos e DNS e capture pacotes somente para perguntas específicas.
- **Confiar em uma execução limpa na sandbox.** Malware com atraso ou que detecta o ambiente pode ficar inativo. Combine a análise com reputação e análise estática.
- **Executar amostras em uma rede de produção.** Use sistemas de análise isolados com acesso de saída controlado.
- **Executar automações SOAR não revisadas que bloqueiam produção.** Um bloqueio indevido de um endereço CDN pode derrubar um serviço de negócio. Exija aprovação para ações de alto impacto.
- **Esquecer de preservar evidências.** Calcule hashes e armazene arquivos e capturas com o registro de quem os manuseou.
- **Coletar dados que ninguém consulta.** Cada fonte deve responder a uma pergunta definida.
:::

:::exam-lens Foco do exame
- Associe cada pergunta à família de ferramentas adequada: pacotes, fluxos, endpoint, e-mail, sandbox, SIEM ou SOAR.
- Interprete saídas simples, como um filtro tcpdump, uma consulta de hash ou um veredito da sandbox.
- Explique o que uma sandbox pode e não pode comprovar.
- Descreva como SOAR acelera a triagem e onde a aprovação humana deve permanecer.
- Reconheça os limites de cada fonte diante de criptografia e evasão.
:::

## Resumo

- Fluxos mostram quem se comunicou e quanto tráfego trocou; pacotes mostram o conteúdo; endpoints mostram o que foi executado.
- Sandboxes revelam comportamento, mas podem ser enganadas. Reputação e DNS passivo acrescentam contexto.
- Um SIEM correlaciona logs e um SOAR executa etapas repetíveis.
- Escolha a ferramenta menos custosa que responda à pergunta e passe a ferramentas mais profundas quando necessário.
- Proteja e documente cada artefato coletado.
