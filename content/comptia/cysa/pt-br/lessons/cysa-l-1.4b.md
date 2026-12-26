---
id: cysa-l-1.4b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.4
lang: pt-br
title: 'Threat hunting: hipóteses, dados e técnicas'
summary: Como iniciar uma busca com uma hipótese, quais dados e métodos usar e como transformar resultados em detecções permanentes.
origin: ai-draft
sources:
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-23
  expect:
  - tactics
- url: https://csrc.nist.gov/pubs/sp/800/150/final
  title: SP 800-150, Guide to Cyber Threat Information Sharing (NIST)
  checked: 2026-11-23
  expect:
  - cyber threat information sharing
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
Seu SOC não confirmou nenhum incidente nos últimos três meses e o painel está todo verde. O CISO pergunta se isso significa que a organização está segura ou às cegas. Alertas só são disparados para o que as regras conhecem. Threat hunting é a busca por atividades de adversários que as detecções existentes não identificaram. A busca desta semana parte de um relatório segundo o qual invasores abusam de tarefas agendadas para persistir em servidores. Você vai testar se algum servidor apresenta esse comportamento.
:::

## O que você precisa saber

### O que é e o que não é threat hunting

Threat hunting é uma busca proativa conduzida por analistas em dados, à procura de sinais de comprometimento não sinalizados por ferramentas automatizadas. Parte da premissa de que uma invasão pode já existir (assuma o comprometimento) e pergunta onde ela estaria oculta. Não é o mesmo que triagem, que responde a um alerta, nem que uma varredura de vulnerabilidades, que procura falhas.

Uma busca tem início, uma pergunta, e termina com uma resposta, uma detecção nova, uma lacuna registrada ou um incidente. Mesmo quando nada é encontrado, ela é útil se registrar quais dados foram examinados e quais lacunas existem.

### Gatilhos para iniciar uma busca

- **Orientada por inteligência.** Uma nova campanha ou técnica aparece em um relatório. Comece pelos indicadores ou TTPs.
- **Orientada por hipótese.** “Se um invasor roubou credenciais de administrador de domínio, veríamos logins dessa conta fora do horário comercial e em hosts incomuns.”
- **Orientada por anomalia.** Linhas de base e estatísticas mostram valores atípicos, como um servidor com um processo muito raro.
- **Orientada por ativos críticos.** Comece pelo que mais importa, como sistemas de pagamento ou código-fonte, e pergunte quem poderia acessá-lo e como.
- **Após um incidente.** Depois de um incidente, procure a mesma técnica em outros locais.

### Ciclo da busca

1. **Hipótese.** Uma frase testável associada a uma técnica e aos dados disponíveis.
2. **Dados.** Identifique os logs necessários. Se não existirem, isso também é um achado.
3. **Investigação.** Consulte, filtre e aprofunde a pesquisa. Use linhas de base para excluir atividade normal.
4. **Resolução.** Classifique como benigno, suspeito (escalar) ou malicioso (incidente).
5. **Operacionalização.** Converta consultas úteis em detecções agendadas, corrija lacunas de visibilidade e documente a busca.

### Técnicas

- **Empilhamento (análise de frequência).** Conte eventos em toda a frota e examine os casos raros. Um processo visto em 1 de 900 servidores merece mais atenção que um visto em 899.
- **Agrupamento e clusterização.** Organize por usuário, host, processo pai ou destino.
- **Análise de linha do tempo e sequência.** O que ocorreu antes e depois do evento suspeito?
- **Linha de base e desvio.** Compare com o comportamento histórico da mesma entidade.
- **Busca de indicadores.** Pesquise retroativamente hashes, domínios e IPs.
- **Análise de cauda longa e strings.** Examine os user agents, linhas de comando e nomes de tarefas agendadas menos comuns.

### Alvos comuns de busca

- Uso de ferramentas nativas do sistema (living off the land): ferramentas legítimas, como PowerShell, WMI, `certutil`, `bitsadmin` e `mshta`, usadas para fins maliciosos.
- Persistência: tarefas agendadas, serviços, chaves Run e novas chaves SSH.
- Acesso a credenciais: acesso à memória LSASS, Kerberoasting (muitas solicitações de tickets de serviço) e DCSync.
- Movimentação lateral: criação remota de serviços, compartilhamentos administrativos SMB e RDP entre estações.
- Comando e controle: beaconing, certificados TLS raros e anomalias DNS.
- Preparação e exfiltração de dados: arquivos compactados seguidos de grandes uploads.

### Dados e ferramentas de busca

SIEM, consoles de consulta EDR, logs Zeek e DNS, logs de autenticação e trilhas de auditoria da nuvem são os principais repositórios. Notebooks Jupyter ajudam com estatísticas e visualizações. Documente cada busca em um caso ou biblioteca de buscas com hipótese, técnica ATT&CK, fontes de dados, consultas, resultado e acompanhamento.

## Como funciona na prática

Hipótese: “Um invasor com acesso administrativo a um servidor criou uma tarefa agendada que executa um script em uma pasta gravável pelo usuário.” Técnica ATT&CK: Scheduled Task/Job (T1053). Dados: eventos Windows Security 4698 (tarefa criada) e criação de processo Sysmon.

**1. Consulte a criação de tarefas.**

```text
index=wineventlog EventCode=4698 earliest=-30d
| rex field=TaskContent "<Command>(?<cmd>[^<]+)</Command>"
| rex field=TaskContent "<Arguments>(?<args>[^<]*)</Arguments>"
| stats count dc(host) as hosts values(user) as creators by cmd
| sort count
```

**2. Empilhe e examine os casos raros.** Tarefas comuns, como as do agente de backup, aparecem em centenas de servidores. A cauda mostra:

```text
cmd                                   count hosts creators
C:\Windows\System32\cleanmgr.exe        312   312  SYSTEM
C:\Program Files\Veeam\...\agent.exe    241   241  SYSTEM
C:\ProgramData\upd\svcupd.bat             1     1  svc-deploy
C:\Windows\System32\cmd.exe               2     2  jlima
```

`svcupd.bat` em `ProgramData` foi criada em um servidor por `svc-deploy`, uma conta de serviço que nunca deveria criar tarefas. Duas tarefas `cmd.exe` criadas por um usuário identificado também são suspeitas.

**3. Aprofunde a pesquisa.** Para o host com um arquivo batch, descubra o que a tarefa executa, quem fez login como `svc-deploy` antes dela e de onde veio esse login.

```text
index=wineventlog host=SRV-FIN-07 EventCode=4624 user=svc-deploy earliest=-30d
| table _time LogonType IpAddress WorkstationName
```

O login ocorreu por RDP (tipo 10) a partir da estação WS-0231, às 02:11. Uma conta de serviço não deve fazer logon interativo. O conteúdo do arquivo, lido em disco, baixa um script de um IP externo.

**4. Resolva.** É um verdadeiro positivo. Abra um incidente, contenha SRV-FIN-07 e WS-0231, redefina a conta de serviço, pesquise em outros servidores o hash do arquivo e logins `svc-deploy` de estações de trabalho.

**5. Operacionalize.** Crie duas detecções: criação de tarefa por conta fora da lista permitida e qualquer logon tipo 10 de conta de serviço. Acrescente cobertura Sysmon aos servidores sem ela. Registre a busca, sua data, hipótese, dados, resultado e regras novas.

### Busca e atividades relacionadas

| Atividade | Gatilho | Resultado |
| --- | --- | --- |
| Triagem de alertas | Uma detecção é disparada | Encerrar ou escalar o alerta |
| Threat hunting | Hipótese | Achado, detecção nova ou lacuna |
| Varredura de vulnerabilidades | Agenda | Lista de falhas |
| Teste de penetração | Engajamento | Prova de caminhos exploráveis |
| Resposta a incidentes | Incidente confirmado | Contenção e recuperação |

:::predict Um evento de tarefa agendada cita uma conta de serviço, mas o servidor não tem registros de criação de processos para aquela hora. A tarefa é benigna e qual é a próxima etapa útil?
A ausência do registro de processo não torna a tarefa benigna. Ela limita o que a busca pode estabelecer. Preserve o evento de criação da tarefa e examine seu criador, definição, função do host e registros de alteração aprovados. Verifique se o registro de processos estava habilitado e funcionando naquele servidor no horário. Depois compare o nome e a configuração da tarefa com a linha de base conhecida da organização e consulte outras fontes, como o inventário de endpoints ou registros centralizados de configuração de tarefas. Encaminhe o caso para escalonamento se o criador ou a ação não forem autorizados, indicando quais detalhes da execução permanecem desconhecidos. Registre a lacuna de telemetria como resultado da busca e restaure a cobertura ausente antes de declarar que a pesquisa foi completa.
:::

```oca-lab
{
  "id": "cysa-hunt-branch-01",
  "type": "branch",
  "title": "Faça a triagem de uma tarefa agendada incomum",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Uma tarefa foi criada por uma conta de serviço fora da janela normal de implantação. Os logs de processo estão incompletos. Qual é a ação seguinte mais segura?",
      "choices": [
        {
          "label": "Preserve o evento da tarefa, revise sua definição e o registro de alteração e documente a lacuna nos logs.",
          "verdict": "best",
          "outcome": "A busca reúne contexto sem exagerar o que os logs comprovam.",
          "explain": "O evento da tarefa é uma pista. É preciso registrar e verificar a telemetria de processo ausente.",
          "next": "second"
        },
        {
          "label": "Encerre o caso porque não há evento de processo.",
          "verdict": "avoid",
          "outcome": "Evidências possivelmente relevantes são descartadas apesar da visibilidade incompleta.",
          "explain": "A ausência de um registro não prova atividade benigna quando a coleta está incompleta."
        }
      ]
    },
    "second": {
      "prompt": "A ação da tarefa não consta na linha de base aprovada e não existe chamado de alteração. O que o analista deve fazer?",
      "choices": [
        {
          "label": "Exclua a tarefa imediatamente e informe que o host está limpo.",
          "verdict": "avoid",
          "outcome": "Evidências podem se perder e a causa continuará sem análise.",
          "explain": "A remoção sem uma etapa de resposta aprovada pode apagar contexto útil e não determina o escopo."
        },
        {
          "label": "Escale o caso pelo processo de resposta a incidentes, preserve as evidências e pesquise atividade relacionada nas fontes disponíveis.",
          "verdict": "best",
          "outcome": "A constatação será investigada, mantendo claras as evidências e as incertezas.",
          "explain": "Uma tarefa não aprovada deve ser escalada, e a falta de dados de processo continua sendo uma limitação."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Buscar sem hipótese.** “Procurar coisas ruins” não tem critério de parada. Defina primeiro a pergunta.
- **Buscar sem dados suficientes.** Se os logs não existem, registre isso e adicione a fonte em vez de investigar às cegas.
- **Não guardar as consultas.** Uma busca que não pode ser repetida é um recurso perdido. Salve, identifique e revise.
- **Tratar algo raro como malicioso.** Raridade indica que vale investigar. Confirme com contexto antes de declarar um incidente.
- **Ignorar o feedback.** Toda busca bem-sucedida deve gerar uma detecção. Toda busca malsucedida deve registrar as lacunas encontradas.
- **Buscar somente por indicadores.** Buscas comportamentais e por técnicas encontram variantes novas que consultas a indicadores não detectam.
:::

:::exam-lens Foco do exame
- Explique o objetivo do threat hunting e a premissa de assumir o comprometimento.
- Formule uma hipótese a partir de um relatório ou técnica ATT&CK e identifique os dados necessários.
- Reconheça técnicas como empilhamento, linha de base e aprofundamento da pesquisa.
- Descreva como os resultados se tornam detecções, chamados ou incidentes.
- Compare threat hunting com triagem, varredura e testes.
:::

## Resumo

- A busca procura o que as detecções deixaram passar e começa com uma hipótese e os dados disponíveis.
- Empilhamento e linhas de base expõem comportamentos raros em grandes conjuntos de dados.
- Toda busca termina em incidente, detecção nova, correção de visibilidade ou resultado negativo documentado.
- IDs de técnicas ATT&CK permitem comparar buscas e relacioná-las à cobertura.
- Registre hipótese, consultas e resultado para que o trabalho possa ser reaproveitado.
