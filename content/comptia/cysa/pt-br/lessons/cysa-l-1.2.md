---
id: cysa-l-1.2
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.2
lang: pt-br
title: Análise de indicadores de possível atividade maliciosa
summary: Indicadores de rede, host, aplicação e comportamento humano, e como diferenciar uma pista real do ruído normal.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
  title: Indicator of compromise (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - indicator
- url: https://attack.mitre.org/tactics/TA0011/
  title: Command and Control, tactic TA0011 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - command and control
- url: https://attack.mitre.org/techniques/T1071/004/
  title: 'Application Layer Protocol: DNS, technique T1071.004 (MITRE ATT&CK)'
  checked: 2026-11-23
  expect:
  - dns
- url: https://attack.mitre.org/techniques/T1566/
  title: Phishing, technique T1566 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - phishing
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
Na segunda-feira de manhã, a equipe de rede abre um chamado: o tráfego de saída de um notebook do financeiro é pequeno, mas constante. São algumas centenas de bytes a cada 60 segundos para o mesmo endereço IP durante todo o fim de semana, embora o notebook supostamente estivesse suspenso. O suporte não vê nada de errado na tela. Sua tarefa é decidir se isso é malware, o que mais deve ser verificado e quais evidências permitem concluir com segurança. Um indicador é uma pista, não um veredito. Esta lição aborda sinais de rede e de host e como transformá-los em um achado.
:::

## O que você precisa saber

### O que é um indicador

O glossário do NIST descreve um indicador de comprometimento como um artefato observado em uma rede ou sistema operacional que, com alto grau de confiança, indica uma invasão de computador. Na prática, analistas também usam sinais mais fracos, chamados indicadores de ataque ou simplesmente anomalias. A diferença está na confiança. Um hash de arquivo conhecido como malicioso é um sinal forte. Um pico de CPU é fraco. Combine indicadores de fontes diferentes para aumentar a confiança.

Dois hábitos ajudam a manter a análise objetiva:

- **Estabeleça uma linha de base.** O que é normal para esse host, usuário, horário e grupo semelhante? Um contador enviando 2 GB a um armazenamento em nuvem às 03:00 é estranho. Um servidor de backup fazendo o mesmo não é.
- **Correlacione fontes.** Um beacon nos logs do firewall, o processo que abriu o socket no endpoint e a reputação do destino, juntos, formam uma evidência. Cada elemento isolado não basta.

### Indicadores de rede

- **Beaconing.** Malware contata seu servidor de comando e controle (C2) em intervalos regulares. O MITRE ATT&CK descreve a tática Command and Control (TA0011) como técnicas que adversários usam para se comunicar com sistemas sob seu controle. Beacons reais adicionam jitter. Procure intervalos quase regulares, volumes de bytes semelhantes e um padrão duradouro, não uma precisão mecânica.
- **Anomalias de largura de banda.** Um pico repentino de tráfego de saída à noite pode indicar exfiltração. Uma queda repentina pode significar que um serviço parou ou que o tráfego foi redirecionado.
- **Tráfego ponto a ponto incomum.** Estações de trabalho raramente se conectam diretamente entre si por SMB (445), RDP (3389) ou WinRM (5985, 5986). A movimentação lateral usa esses caminhos.
- **Dispositivos não autorizados.** Um endereço MAC desconhecido em uma porta do switch, um novo ponto de acesso Wi-Fi ou um servidor DHCP que não pertence à organização.
- **Varreduras e buscas de hosts.** Um host acessa muitas portas de um alvo, uma varredura de portas, ou uma única porta em muitos alvos, uma busca de hosts, em pouco tempo.
- **Portas e protocolos inesperados.** SSH vindo de uma impressora, SMB pela internet, TLS em uma porta fora do padrão ou DNS que não passa pelos resolvedores da organização.
- **Abuso de DNS.** Subdomínios muito longos e aparentemente aleatórios, muitas consultas TXT e consultas frequentes a domínios recém-registrados podem indicar tunelamento DNS ou algoritmos de geração de domínios. O ATT&CK cataloga DNS como canal de C2 (T1071.004).
- **Uso indevido de protocolo.** Solicitações HTTP com User-Agent estranho, solicitações POST para endereços IP sem nome de host ou um fluxo ICMP com cargas muito maiores que as de um ping.

### Indicadores de host

- **Picos de processador e memória** sem motivo de negócio, como ocorre com cryptominers ou ransomware criptografando arquivos.
- **Mudanças na capacidade do disco.** Um disco que enche rapidamente pode indicar preparação para exfiltração ou gravação de cópias criptografadas por ransomware.
- **Software, serviços e tarefas agendadas não autorizados**, especialmente em pastas graváveis pelo usuário, como `%APPDATA%`, `%TEMP%` e `/tmp`.
- **Artefatos de persistência.** Novas chaves Run, serviços, entradas cron ou chaves SSH.
- **Mudanças de privilégio.** Um usuário comum adicionado ao grupo local Administrators ou uma conta de serviço passando a fazer logon interativo.
- **Processos maliciosos.** Relações pai e filho estranhas, binários sem assinatura ou nomes que imitam arquivos do sistema com erros de digitação, como `scvhost.exe` e `svch0st.exe`.
- **Indícios de preparação de exfiltração.** Arquivos compactados (`.7z`, `.rar`, `.zip`) criados em pastas temporárias ou públicas, muitas vezes protegidos por senha.
- **Evasão de defesa.** Ferramentas de segurança interrompidas, logs de eventos apagados (evento Windows 1102) ou alteração intencional de timestamps dos arquivos.

## Como funciona na prática

Analise o notebook camada por camada.

**1. Confirme o padrão na camada de rede.** Extraia os registros do firewall ou NetFlow para o IP do notebook, 10.20.14.37, durante o fim de semana e meça o intervalo entre conexões.

```text
index=fw src_ip=10.20.14.37 dest_ip=203.0.113.50 earliest=-3d
| sort 0 _time
| streamstats current=f last(_time) as prev
| eval delta=_time-prev
| stats count avg(delta) as avg_s stdev(delta) as sd_s avg(bytes_out) as avg_out by dest_ip, dest_port
```

Saída:

```text
dest_ip       dest_port  count  avg_s  sd_s  avg_out
203.0.113.50  443        4312   60.2   3.8   412
```

4.312 conexões separadas por cerca de 60 segundos, com desvio padrão inferior a 4 segundos e volumes de bytes quase idênticos, indicam um beacon com jitter baixo. A porta é 443, permitida pelo firewall, mas o destino é um IP sem nome de host.

**2. Identifique o processo.** Consulte o EDR para saber qual processo é responsável por esses sockets. Suponha que a resposta seja `OneDriveUpdater.exe` em `C:\Users\Public\`. O OneDrive legítimo fica em `%LOCALAPPDATA%\Microsoft\OneDrive` e é assinado pela Microsoft. A verificação da assinatura, a consulta do hash e a comparação do caminho reforçam a conclusão.

**3. Verifique a reputação e a idade.** Consulte 203.0.113.50 e qualquer nome de host que tenha sido resolvido para esse endereço na plataforma de inteligência de ameaças. Veja quando o destino apareceu pela primeira vez nos logs da organização. Um destino nunca visto antes de sexta-feira é uma pista forte.

**4. Procure outros hosts.** Pesquise em todos os hosts o mesmo destino, o mesmo caminho de processo e o mesmo hash.

```text
index=fw dest_ip=203.0.113.50 earliest=-30d | stats dc(src_ip) as hosts values(src_ip) as sources
```

Se três hosts aparecerem, você tem um incidente, não apenas um alerta.

**5. Decida e documente.** Registre a cadeia de evidências: padrão de rede, processo, caminho, assinatura, reputação e propagação. Anote o que ainda é desconhecido, como quais dados saíram. Escale conforme o plano de resposta a incidentes.

### Como diferenciar ruído de sinal

| Observação | Explicação benigna | O que indicaria atividade maliciosa |
| --- | --- | --- |
| Conexões regulares de saída | Verificação de atualização, agente de monitoramento | Processo desconhecido, IP sem nome, caminho estranho |
| CPU alta | Verificação de antivírus, compilação | Binário sem assinatura, conexão com pool de mineração |
| Novo usuário administrador | Admissão planejada | Sem chamado de alteração, criação à noite |
| Upload grande | Backup, exportação de vídeo | Destino incomum, arquivo compactado preparado antes |
| Muitas falhas de login | Usuário esqueceu a senha | Muitas contas, uma origem e depois um login bem-sucedido |
| DNS para muitos domínios novos | CDN, publicidade | Nomes com alta entropia, respostas TXT, um único processo |

:::predict Evidência: um laptop fez 4,312 conexões HTTPS para um IP direto em intervalos de cerca de 60 segundos, com volumes de bytes semelhantes, e o EDR atribui os sockets a um nome parecido com atualizador em um diretório público de usuário. Quais evidências devem determinar se isso é benigno?
Verifique a assinatura, o hash, o caminho, o proprietário e a implantação normal do executável; depois compare o destino e o processo na frota. A regularidade do intervalo, sozinha, não determina o resultado. Preserve o padrão de rede e registre o que as evidências do host confirmam ou deixam desconhecido.
:::
```oca-lab
{
  "id": "cysa-12-indicator-triage",
  "type": "branch",
  "title": "Avalie um padrão de conexões regulares",
  "start": "pattern",
  "nodes": {
    "pattern": {
      "prompt": "Um laptop se conecta a um endereço desconhecido a cada minuto, com volumes de bytes semelhantes. Qual é a melhor próxima etapa?",
      "choices": [
        {
          "label": "Declare comprometimento apenas com base no padrão de horários.",
          "verdict": "avoid",
          "outcome": "Um atualizador benigno ou serviço de monitoramento pode ser classificado incorretamente.",
          "explain": "Uma única característica de rede não comprova atividade maliciosa."
        },
        {
          "label": "Use o EDR para identificar o processo e preservar seu caminho, assinatura e hash.",
          "verdict": "best",
          "outcome": "O analista pode comparar o comportamento com um aplicativo conhecido e continuar a avaliação de escopo na frota.",
          "explain": "A regularidade dos horários é um indicador, mas a identidade do processo e o contexto ajudam a determinar seu significado.",
          "next": "compare"
        }
      ]
    },
    "compare": {
      "prompt": "O processo tem um caminho incomum e um hash desconhecido. Como o analista deve avaliar o escopo?",
      "choices": [
        {
          "label": "Pesquise somente o laptop atual e trate a ausência de um segundo alerta como prova de isolamento.",
          "verdict": "avoid",
          "outcome": "Hosts possivelmente relacionados continuam sem verificação.",
          "explain": "Um resultado local não determina o escopo em toda a frota."
        },
        {
          "label": "Pesquise na telemetria da frota o hash, o caminho e o destino, registrando o intervalo de tempo e a cobertura dos sensores.",
          "verdict": "best",
          "outcome": "A equipe pode identificar hosts relacionados e indicar onde a visibilidade é incompleta.",
          "explain": "Indicadores consistentes e uma janela de cobertura explícita tornam o resultado do escopo verificável."
        }
      ]
    }
  }
}
```

### Exemplo resolvido: diferenciar um indicador de uma conclusão

Suponha que o padrão de conexão apareça em um laptop no fim do sábado. Primeiro, confirme se os registros do firewall usam o fuso horário esperado e se o cálculo dos intervalos usa eventos ordenados desse host. Um registro ausente pode fazer um intervalo parecer maior do que foi; portanto, anote se a coleta foi contínua. Em seguida, consulte o EDR para identificar o processo responsável e compare o caminho completo com o inventário de software aprovado. Verifique o status da assinatura e o hash em relação à versão implantada pela equipe de TI. Um nome de produto conhecido em um diretório desconhecido não basta para considerá-lo seguro. Se o arquivo não tiver assinatura ou o hash não constar na implantação aprovada, mantenha o indicador em aberto e pesquise o mesmo hash e destino em outros endpoints. Registre a janela da consulta, as fontes e a quantidade de resultados. Se o sensor do endpoint estava offline, classifique o escopo como desconhecido em vez de informar que nenhum outro host foi afetado. Essa sequência fornece ao responsável pelo incidente evidências para decidir sem tratar um padrão como prova.

:::warning Erros comuns
- **Tratar tráfego regular como necessariamente malicioso.** Atualizadores e agentes de monitoramento também enviam beacons. Identifique o processo antes de decidir.
- **Classificar CPU alta como achado confirmado.** É uma pista. Correlacione-a com o nome do processo, um hash e uma conexão de rede.
- **Parar no primeiro host.** Se um notebook envia beacons, procure o mesmo destino em todos os lugares, inclusive em hosts que estão desligados agora.
- **Ignorar tráfego criptografado.** Você não consegue ler seu conteúdo, mas ainda pode medir horário, volume, destino e detalhes do certificado.
- **Confiar em um único feed.** Um IP não sinalizado por serviços de reputação não está necessariamente limpo. Invasores alugam infraestrutura nova para cada campanha.
- **Pular a linha de base.** Sem saber o que é normal, toda anomalia é apenas um palpite.
:::

:::exam-lens Foco do exame
- Reconheça um indicador em uma descrição de log, pacote ou processo e classifique-o: beaconing, varredura, exfiltração, persistência, escalonamento de privilégios ou evasão.
- Decida qual fonte de dados adicional confirma ou refuta um indicador.
- Diferencie explicações provavelmente benignas de maliciosas usando linhas de base.
- Conheça portas e protocolos frequentemente abusados (445, 3389, 5985, 53, 443) e reconheça usos incomuns.
- Escolha a próxima etapa investigativa em vez de iniciar contenção com base em evidências fracas.
:::

## Resumo

- Indicadores têm diferentes níveis de confiança. Combine evidências de rede, host e inteligência de ameaças.
- Beaconing aparece como intervalos regulares, volumes constantes e um único destino, geralmente com algum jitter.
- Sinais de host incluem processos e caminhos estranhos, nova persistência, novos privilégios e arquivos preparados para exfiltração.
- Compare sempre com uma linha de base e procure o mesmo indicador em toda a frota.
- Registre o que se sabe, o que não se sabe e qual fonte deve ser consultada em seguida.
