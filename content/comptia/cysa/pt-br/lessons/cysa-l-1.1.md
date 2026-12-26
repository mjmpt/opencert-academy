---
id: cysa-l-1.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.1
lang: pt-br
title: Arquitetura de sistemas e redes para operações de segurança
summary: Como logs, sistemas operacionais, plataformas de nuvem e contêineres, identidade, criptografia e segmentação determinam o que um analista
  consegue observar e impedir.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/92/final
  title: Guide to Computer Security Log Management (NIST SP 800-92)
  checked: 2026-12-13
  expect:
  - Guide to Computer Security Log Management
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)
  checked: 2026-11-23
  expect:
  - log management
- url: https://csrc.nist.gov/pubs/sp/800/207/final
  title: SP 800-207, Zero Trust Architecture (NIST)
  checked: 2026-11-23
  expect:
  - zero trust
- url: https://csrc.nist.gov/glossary/term/attack_surface
  title: Attack surface (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - attack surface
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
Um chamado de fraude na folha de pagamento chega para você. Alguém alterou os dados bancários de 14 funcionários em uma noite de sexta-feira. A aplicação de RH diz que a alteração veio da conta de um gerente. O gateway VPN mostra que essa conta fez login em Lisboa às 21:58. O controlador de domínio mostra a mesma conta se autenticando no escritório às 21:55. Um colega analista diz que os logs não provam nada porque o relógio do servidor da aplicação está sete minutos adiantado. Você tem três fontes de logs, um relógio adiantado e um gerente que quer uma linha do tempo até segunda-feira. Esta lição trata da infraestrutura que torna essa linha do tempo possível: a origem dos logs, como são coletados e o que os torna confiáveis.
:::

## O que você precisa saber

### Por que arquitetura é um tema de operações de segurança

Um analista de SOC não trabalha sem contexto. Cada alerta que você analisa depende do que o ambiente registra, por quanto tempo mantém os dados e como esses registros chegam a um local pesquisável. Se um sistema não gera logs, não é possível detectar atividades nele. Se os logs ficam apenas no host comprometido, o invasor pode apagá-los. Decisões de arquitetura tomadas meses antes determinam se uma investigação leva vinte minutos ou nunca termina.

A orientação de gerenciamento de logs do NIST, SP 800-92, com um guia de planejamento Rev. 1 em rascunho, descreve o gerenciamento como o processo de gerar, transmitir, armazenar, acessar e descartar dados de log. Trate-o como um pipeline de cinco etapas e procure a etapa mais fraca.

### O pipeline de logs

1. **Geração.** Sistemas operacionais, aplicações, dispositivos de rede e serviços em nuvem registram eventos. O que registram depende de configuração. Uma instalação padrão do Windows não registra linhas de comando de processos no evento 4688 até que você habilite essa política de auditoria e a opção adicional de linha de comando.
2. **Coleta e transporte.** Agentes, como Windows Event Forwarding, Beats e daemons syslog, ou consultas sem agente, como polling de API para SaaS, enviam eventos a um coletor. O transporte deve ser confiável e protegido: use syslog sobre TLS (RFC 5425), em vez de UDP 514 sem criptografia, quando perda ou adulteração forem relevantes.
3. **Normalização e análise.** Um firewall registra `src=10.1.4.22`, um evento Windows registra `IpAddress`, e um log de nuvem registra `sourceIPAddress`. O SIEM mapeia esses valores para campos comuns, de modo que uma consulta encontre todos eles.
4. **Armazenamento e retenção.** Armazenamento rápido atende às pesquisas recentes; armazenamento frio, mais barato, atende ao período de conformidade. A retenção vem da política e dos regulamentos, não do tamanho do disco.
5. **Análise e resposta.** Inclui regras de correlação, painéis, buscas de ameaças e gerenciamento de casos.

### Horário e identidade conectam os eventos

A correlação exige dois elementos em cada evento: um timestamp preciso e uma identidade estável.

- **Horário.** Todos os sistemas devem sincronizar com a mesma fonte confiável usando NTP, e os logs devem ser armazenados em UTC. Um desvio de sete minutos, como no cenário, torna a ordem dos fatos incerta. O login VPN ocorreu antes ou depois da alteração? Registre o deslocamento original do fuso quando uma fonte não puder emitir UTC.
- **Identidade.** Um sistema pode registrar o usuário como `jsmith`, outro como `jsmith@corp.example` e um terceiro como um SID numérico. Uma boa normalização associa os valores à mesma pessoa. Sem isso, você pode não perceber que três alertas pertencem à mesma conta.

### De onde vêm os logs

| Fonte | Eventos comuns | Por que interessam ao analista |
| --- | --- | --- |
| Controlador de domínio | Logons (4624, 4625), tickets Kerberos (4768, 4769), alterações em grupos (4728, 4732) | Abuso de contas e movimentação lateral |
| Endpoint (EDR, Sysmon) | Criação de processos, conexões de rede, gravação de arquivos | O que foi executado e o que acessou |
| Firewall e proxy | Conexões permitidas ou negadas, categorias de URL | Comando e controle, exfiltração |
| Servidor DNS | Consultas e respostas | Beaconing, tunelamento e domínios recém-registrados |
| Gateway de e-mail | Rastreamento de mensagens, vereditos de anexos, resultados DMARC | Entrega de phishing e falsificação |
| Plano de controle da nuvem | Chamadas de API, logins, alterações de políticas | Tomada de conta e configurações incorretas |
| Servidor web e WAF | Solicitações, códigos de status, regras acionadas | Tentativas de injeção e varredura |

### Conceitos de arquitetura que o exame espera que você identifique

- **Segmentação.** Divide a rede em zonas com caminhos filtrados entre elas, como VLAN de usuários, servidores, administração, convidados e OT. Limita a movimentação lateral e cria pontos de controle com logs detalhados. Em uma rede plana, cada host pode alcançar muitos outros.
- **Zero Trust.** O NIST SP 800-207 descreve uma abordagem que não confia por padrão em nenhuma localização de rede e avalia cada solicitação de acesso conforme identidade, estado do dispositivo e contexto. Nas operações, isso significa mais telemetria por solicitação: logs de decisão de políticas, postura do dispositivo e autorização por sessão.
- **Defesa em profundidade.** Usa controles em camadas para que a falha de um deles não resulte automaticamente em comprometimento. Os logs devem mostrar cada camada para revelar as falhas.
- **Superfície de ataque.** É o conjunto de pontos em que um invasor pode tentar entrar ou extrair dados: serviços expostos, contas, APIs e integrações de terceiros. O NIST a define como os pontos no limite de um sistema em que um invasor pode tentar entrar ou retirar dados. Reduzi-la costuma custar menos que detectar cada tentativa.
- **Logs híbridos e de nuvem.** Serviços em nuvem registram atividade no plano de controle, como chamadas de API, separada da atividade do sistema operacional convidado. Você precisa de ambas. O modelo de responsabilidade compartilhada define quem registra cada atividade: o provedor registra a plataforma, e você habilita e mantém os registros do seu tenant.

## Como funciona na prática

Retome o caso da folha de pagamento. Monte a linha do tempo em quatro etapas.

**1. Normalize os horários.** Consulte cada fonte e converta os valores para UTC. A exportação da VPN usa UTC. O controlador de domínio exporta hora local, que no inverno corresponde a UTC+0 neste exemplo. A aplicação de RH informa UTC+0, mas seu relógio tem um desvio evidente. Meça esse desvio com um evento conhecido: uma tarefa agendada que aparece todas as noites às 02:00:00 tanto no log da aplicação quanto no controlador mostra que o relógio da aplicação marca 02:07:04. O desvio é de +7 minutos e 4 segundos. Após a correção, a alteração de RH ocorreu às 21:56:12 UTC, depois do login no escritório (21:55:03) e antes do login VPN (21:58:20 UTC, sem alteração).

```text
# Domain controller, Security log (event 4624, logon type 3), UTC
2026-11-20T21:55:03Z EventID=4624 TargetUserName=mrodrigues LogonType=3 IpAddress=10.20.5.14 WorkstationName=PC-0412

# VPN gateway, UTC
2026-11-20T21:58:20Z user=mrodrigues action=login src_ip=89.115.40.77 geo=PT result=success

# HR app audit log, raw (clock ahead by 00:07:04)
2026-11-20T22:03:16Z user=mrodrigues action=UpdateBankDetails target=emp_00871
```

Após corrigir o relógio, o evento de RH ocorreu às 21:56:12Z, 2 minutos e 8 segundos antes do login VPN em Lisboa. O controlador de domínio registrou um login anterior no PC-0412. Vale investigar essa estação. Esses registros, por si sós, não identificam o dispositivo que enviou a alteração nem comprovam que o PC-0412 foi comprometido.

**2. Pesquise pela identidade.** Preserve os logs originais. Exporte a janela do incidente das três fontes para uma tabela de trabalho chamada `events`. Mapeie `TargetUserName` e `user` para `account`. Identifique cada `source` como `dc`, `vpn` ou `hr`. Armazene os timestamps registrados como segundos Unix em `raw_utc`. Esta consulta SQL subtrai 424 segundos apenas dos registros de RH desta janela. Verifique novamente o desvio antes de aplicar esse ajuste a outro período.

```sql
SELECT source, raw_utc, raw_utc - CASE WHEN source = 'hr' THEN 424 ELSE 0 END AS corrected_utc
FROM events
WHERE account = 'mrodrigues'
ORDER BY corrected_utc
```

**3. Verifique a cobertura.** O agente de endpoint do PC-0412 não informou eventos entre 21:30 e 22:30. O host estava inativo ou deixou de registrar? Confira o horário do último heartbeat. Se o agente parou de comunicar às 21:29, essa interrupção é um achado.

**4. Corrija o pipeline.** Registre as recomendações: aplique NTP com alertas quando o desvio ultrapassar um segundo, envie os logs de auditoria da aplicação ao SIEM em menos de um minuto em vez de uma vez por noite e encaminhe os logs a um coletor que o administrador da aplicação não possa modificar.

### Retenção e integridade

Mantenha os logs pelo tempo necessário para cobrir a detecção mais lenta que você espera. Muitas invasões são descobertas meses após a entrada inicial. Proteja a integridade com armazenamento WORM ou encadeamento de hashes, limite quem pode excluir dados e encaminhe os registros para fora do host imediatamente. Assim, alguém com privilégios de root no servidor não poderá reescrever o histórico. Registre o que a política exige, mas evite dados sensíveis, como senhas em parâmetros de URL, números completos de cartão e tokens. Registrá-los cria outro repositório que também precisa de proteção.

## Comparação de opções de arquitetura

| Opção | Benefício para operações de segurança | Custo ou risco |
| --- | --- | --- |
| SIEM central com agentes | Uma busca entre fontes e correlação | Manutenção dos agentes, custo de ingestão, alvo de alto valor |
| Coleta de API sem agente | Não instala software em SaaS ou equipamentos de rede | Limites de taxa, atraso nos eventos |
| Somente logs locais | Baixo custo | Perda em caso de comprometimento ou falha de disco |
| Syslog por UDP | Simples e leve | Pode haver perda ou falsificação |
| Syslog TLS ou canal de agente criptografado | Transporte confiável e confidencial | Gerenciamento de certificados |
| Rede segmentada | Pontos de controle e menor alcance do incidente | Mais regras para manter |
| Rede plana | Fácil de operar | Movimentação lateral rápida e tráfego ruidoso |

:::predict Evidência: o relógio do aplicativo de RH está adiantado 7 minutos e 4 segundos, o logon na estação de trabalho antecede a alteração bancária corrigida e o acesso pela VPN ocorre depois dela. O que a linha do tempo pode estabelecer?
Ela estabelece a ordem dos eventos após a correção e torna PC-0412 um host útil para investigação. Não prova que a estação de trabalho enviou a alteração ou foi comprometida. Antes de afirmar isso, verifique a cobertura dos endpoints e os registros de sessão ou solicitação do aplicativo.
:::

:::warning Erros comuns
- **Confiar nos timestamps sem verificar o relógio.** Confirme o desvio usando um evento compartilhado antes de montar uma linha do tempo. Verifique o fuso horário separadamente do desvio do relógio.
- **Supor que uma fonte de logs existe porque o produto a oferece.** Verifique se a política de auditoria está habilitada, se o agente está em execução e se os eventos chegam. Uma fonte silenciosa pode parecer um host sem atividade.
- **Coletar tudo sem ajustar nada.** Terabytes de logs de depuração podem esconder os seis eventos necessários. Defina que pergunta cada fonte responde e colete com esse objetivo.
- **Permitir que administradores editem os próprios logs.** Se quem administra um servidor também pode apagar sua trilha de auditoria, falta separação de funções.
- **Ignorar os logs do plano de controle da nuvem.** Logs do sistema operacional convidado não mostram alguém criando uma chave de acesso pela API.
- **Guardar segredos nos logs.** Uma linha de depuração com um bearer token representa uma credencial exposta, pronta para ser encontrada em uma pesquisa.
:::

:::exam-lens Foco do exame
- Decida qual fonte de logs responde a uma pergunta e o que fazer quando as fontes divergem. Primeiro, verifique a sincronização do horário.
- Reconheça por que logs centralizados, protegidos e sincronizados são pré-requisitos para detecção e perícia forense.
- Aplique segmentação, Zero Trust, defesa em profundidade e superfície de ataque a um cenário de operações.
- Explique a diferença entre coleta com agente e sem agente, e entre transporte confiável e de melhor esforço.
- Saiba que decisões sobre retenção e integridade têm consequências legais e investigativas.
:::

## Resumo

- A detecção depende do que é registrado, como os dados são transportados e por quanto tempo são mantidos.
- Use NTP em todos os sistemas e armazene a hora em UTC para ordenar eventos de sistemas diferentes.
- Normalize campos e identidades para acompanhar uma pessoa ou um host entre fontes em uma única pesquisa.
- Encaminhe rapidamente os logs para fora do host de origem e proteja sua integridade.
- Segmentação e Zero Trust reduzem o alcance de uma invasão e acrescentam telemetria em cada ponto de decisão.
- Uma fonte silenciosa de logs é um achado até que se prove que o host simplesmente está inativo.
