---
id: cysa-l-1.2b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.2
lang: pt-br
title: Indicadores de aplicações, identidade, e-mail e nuvem
summary: Leitura de logs web, registros de autenticação, cabeçalhos de e-mail e logins na nuvem para identificar injeção, ataques a credenciais,
  phishing e tomada de contas.
origin: ai-draft
sources:
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
- url: https://attack.mitre.org/techniques/T1566/
  title: Phishing, technique T1566 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - phishing
- url: https://www.rfc-editor.org/rfc/rfc7489
  title: RFC 7489, DMARC (IETF)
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
Três alertas chegam em dez minutos. O firewall de aplicações web sinaliza uma sequência de solicitações com `' OR 1=1` em um parâmetro de busca. O provedor de identidade informa um login bem-sucedido de um usuário do financeiro em um país onde a empresa não atua, minutos depois de o mesmo usuário ter feito login na sede. Um terceiro chamado encaminha um e-mail parecido com um aviso de entrega que solicita login. Os alertas vêm de três ferramentas, mas um único adversário pode estar por trás deles. Você precisa interpretar cada artefato conforme seu contexto e decidir qual merece atenção primeiro.
:::

## O que você precisa saber

### Indicadores de aplicação

Aplicações deixam registros próprios, diferentes dos sinais de host ou rede.

- **Tentativas de injeção.** SQL injection, command injection e cross-site scripting aparecem como sintaxe em parâmetros: aspas, `UNION SELECT`, `;`, `../`, `<script>`. O OWASP Top 10 lista injeção e outras categorias de risco que ajudam a orientar a busca.
- **Páginas de erro detalhadas.** Stack traces ou erros de banco de dados nas respostas mostram que alguém está investigando a aplicação e que ela pode revelar informações.
- **Tamanhos de resposta incomuns.** Uma busca normal retorna alguns KB. Uma resposta de 8 MB no mesmo endpoint pode indicar extração de dados.
- **Novas contas ou mudanças de privilégio** na aplicação fora do fluxo administrativo normal.
- **Conexões de saída do servidor.** Um servidor web que começa a fazer solicitações para a internet pode estar comprometido por um webshell ou por server-side request forgery.
- **Interrupção do serviço e lacunas nos logs.** Falhas após uma entrada preparada podem indicar corrupção de memória. Uma lacuna no log pode ser adulteração ou falha do agente.
- **Padrões de autenticação incomuns.** Credential stuffing usa muitas contas e poucas tentativas por conta, geralmente de uma origem. Password spraying tenta uma senha em muitas contas. Brute force tenta muitas senhas em uma conta.

### Indicadores de identidade e nuvem

Hoje, a maioria das invasões envolve uma identidade roubada em algum momento.

- **Deslocamento impossível.** Dois logins do mesmo usuário, em locais distantes e em um intervalo menor que o tempo de viagem possível. Considere possíveis falsos positivos causados por saídas VPN e operadoras móveis.
- **Novo dispositivo ou user agent** para um usuário antigo.
- **Fadiga de MFA.** Muitas solicitações push negadas, seguidas de uma aprovada.
- **Regras de caixa de correio.** Uma regra criada após um login suspeito que encaminha e-mails para fora ou apaga avisos de segurança.
- **Uso indevido de token ou chave.** Uma access key usada a partir de um IP desconhecido ou um aplicativo OAuth que recebeu permissões amplas.
- **Mudanças de privilégios no plano de controle.** Nova atribuição de função, política que desativa logs ou snapshot compartilhado com uma conta externa.

### Indicadores de e-mail

- **Divergências nos cabeçalhos.** O campo visível `From:` difere de `Return-Path` ou `Reply-To`.
- **Resultados de autenticação.** Os resultados de SPF, DKIM e DMARC aparecem no cabeçalho `Authentication-Results`. DMARC (RFC 7489) permite que o responsável pelo domínio defina como tratar mensagens sem alinhamento. Uma falha em uma mensagem que diz ser do CEO da própria empresa é uma pista forte.
- **Domínios parecidos.** `paypa1.com`, `micros0ft-support.net` ou uma imitação usando caracteres Unicode.
- **Links ofuscados.** Encurtadores de URL, redirecionamentos, parâmetros codificados e texto exibido diferente do destino real.
- **Tipos de anexo.** Arquivos Office com macros, ISO ou LNK, e arquivos compactados protegidos por senha. O ATT&CK agrupa essas técnicas em Phishing (T1566).
- **Urgência e pressão.** Engenharia social também é um indicador, embora nenhum log a registre. Uma ligação urgente pedindo redefinição de MFA é um sinal inicial.

## Como funciona na prática

**Alerta 1, a solicitação web.** A linha de log do WAF:

```text
203.0.113.77 [23/Nov/2026:09:41:12 +0000] "GET /search?q=widgets'%20OR%201=1-- HTTP/1.1" 200 8423917 "-" "sqlmap/1.8"
```

Três detalhes importam. O conteúdo `' OR 1=1--` é uma tentativa clássica de SQL injection. O User-Agent identifica o sqlmap, uma ferramenta automatizada. O status é 200 e a resposta tem 8.423.917 bytes. Um status 200 com um corpo enorme pode significar que a injeção funcionou. Consulte os logs da aplicação no mesmo horário, examine o log de consultas do banco e verifique se o endpoint usa consultas parametrizadas.

**Alerta 2, o login.** Dados do provedor de identidade:

```text
2026-11-23T09:12:40Z user=ana.silva result=success ip=198.51.100.23 country=PT device=corp-laptop mfa=push
2026-11-23T09:44:05Z user=ana.silva result=success ip=203.0.113.88 country=RO device=unknown mfa=push
```

Os logins ocorreram em países diferentes, com 32 minutos de intervalo e em um dispositivo novo. O segundo login exigiu aprovação push. Verifique os logs de MFA para saber se houve várias solicitações negadas antes da aprovação, confira regras de caixa de correio criadas após 09:44 e examine os recursos acessados pela sessão.

```text
index=idp user=ana.silva earliest=-24h
| stats count(eval(result="failure")) as fails count(eval(mfa_result="denied")) as denied by ip
```

**Alerta 3, o e-mail.** Leia os cabeçalhos, não o corpo.

```text
Authentication-Results: mx.corp.example; spf=fail smtp.mailfrom=billing@parcel-track.example;
 dkim=none; dmarc=fail header.from=corp.example
From: "Accounts Payable" <ap@corp.example>
Return-Path: <billing@parcel-track.example>
```

O From mostra o domínio da própria empresa, mas `Return-Path` mostra outro. SPF falha, DKIM está ausente e DMARC falha. Se a política for `p=none`, o gateway pode entregar a mensagem mesmo assim. Pesquise outros destinatários, descubra quem clicou e bloqueie o domínio do remetente e o URL.

**Relacione os alertas.** Se o link de phishing apontar para uma página de login falsa e o login de Ana na Romênia ocorrer na hora seguinte, os alertas 2 e 3 provavelmente pertencem à mesma invasão. A tentativa de injeção web pode ser uma varredura oportunista sem relação. Prioridade: contenha primeiro a sessão de Ana e redefina as credenciais. Depois trate a tentativa de injeção.

### Tabela de triagem

| Indicador | Confiança isolada | Melhor evidência de confirmação |
| --- | --- | --- |
| Sintaxe SQL em um URL | Baixa, scanners tentam em todo lugar | Resposta 200 com corpo grande, erros de banco e consultas incomuns |
| Deslocamento impossível | Média | Dispositivo novo, solicitações MFA negadas, regra de caixa de correio |
| SPF e DMARC falham em domínio interno | Alta para falsificação | Evidências de clique e inserção de credenciais |
| Nova regra de encaminhamento da caixa de entrada | Alta | Login anterior a partir de um IP novo |
| Sequência de falhas de login seguida de sucesso | Alta | Mesma origem em todas as tentativas |

### Exemplo resolvido: relacionar evidências de identidade e e-mail

Às 09:44, o provedor de identidade registra uma autenticação bem-sucedida de um dispositivo desconhecido. O usuário relata ter aprovado uma notificação push pouco antes do evento. Um e-mail entregue naquela manhã afirma ser do Contas a Pagar, mas o remetente do envelope difere do remetente visível e os resultados de autenticação falham. Trate esses elementos como pistas relacionadas, não como uma cadeia comprovada. Preserve a mensagem com os cabeçalhos completos e registre os campos originais do evento de identidade. Peça à equipe de identidade que revise a sessão, o registro do dispositivo, o histórico de solicitações de MFA e os recursos acessados após a autenticação. Pesquise nos registros de auditoria da caixa postal regras de encaminhamento, alterações de delegação ou consentimento de aplicativos criados no mesmo período. Se as evidências confirmarem acesso não autorizado, siga o procedimento de contenção da conta e documente cada ação. Se o usuário estava viajando ou usando um serviço gerenciado de acesso seguro, a localização, sozinha, pode induzir ao erro; os detalhes do dispositivo e da sessão ainda precisam ser revisados. O registro do caso deve distinguir observações confirmadas da suspeita de relação entre a mensagem e a autenticação.

:::predict Evidência: o log de identidade mostra um dispositivo novo e uma autenticação bem-sucedida em local distante depois que o usuário aprovou uma notificação push, enquanto os cabeçalhos da mensagem falham em SPF e DMARC para um remetente que se apresenta como interno. Qual evento tem prioridade imediata?
Revise a sessão e o histórico de MFA; em seguida, contenha a sessão da conta conforme o plano de resposta, preservando o e-mail original. As evidências de autenticação e e-mail podem estar relacionadas, mas verifique o acesso e as alterações na caixa postal antes de afirmar essa relação.
:::

:::warning Erros comuns
- **Alertar somente sobre falhas.** O evento perigoso pode ser o sucesso após muitas falhas ou o sucesso de um local novo.
- **Confiar no endereço `From` visível.** Leia sempre os resultados de autenticação e o remetente do envelope.
- **Tratar toda tentativa de scanner como ataque direcionado à sua empresa.** Aplicações expostas à internet recebem strings de injeção constantemente. Examine a resposta, não somente a solicitação.
- **Esquecer a etapa após o comprometimento.** Regras de caixa de correio, novos consentimentos de aplicativos e novas chaves de API ajudam invasores a manter acesso após uma redefinição de senha.
- **Confiar demais na geolocalização.** VPNs e operadoras móveis geram falsos casos de deslocamento impossível. Confirme com dados de dispositivo e sessão.
- **Não preservar a mensagem.** Exporte o e-mail original com os cabeçalhos antes que o gateway o remova.
:::

:::exam-lens Foco do exame
- Identifique indicadores de ataque a aplicações em linhas de log e decida se o ataque teve êxito.
- Diferencie brute force, password spraying e credential stuffing pelos padrões.
- Interprete resultados de autenticação e campos de cabeçalho para identificar falsificação e phishing.
- Detecte sinais de comprometimento de identidade e as ações de persistência que vêm depois.
- Priorize alertas pelo impacto provável e pela relação entre eles.
:::

## Resumo

- Indicadores de aplicação aparecem nas cargas de solicitações, tamanhos de resposta, erros e conexões de saída inesperadas.
- Indicadores de identidade incluem deslocamento impossível, dispositivos novos, fadiga de MFA e novas regras de caixa de correio.
- A análise de e-mail depende dos cabeçalhos e dos resultados de autenticação, não do remetente visível.
- A confiança aumenta quando fontes independentes concordam.
- Relacionar alertas em uma única história define a ordem da resposta.
