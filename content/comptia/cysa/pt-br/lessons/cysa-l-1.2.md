---
id: cysa-l-1.2
exam: cysa
lang: pt-br
title: Análise de indicadores de possível atividade maliciosa
summary: Indicadores de rede, host, aplicação e comportamento humano, e como diferenciar uma pista real do ruído normal.
---

## Cenário

Na segunda-feira de manhã, a equipe de rede abre um chamado: o tráfego de saída de um notebook do financeiro é pequeno, mas constante. São algumas centenas de bytes a cada 60 segundos para o mesmo endereço IP durante todo o fim de semana, embora o notebook supostamente estivesse suspenso. O suporte não vê nada de errado na tela. Sua tarefa é decidir se isso é malware, o que mais deve ser verificado e quais evidências permitem concluir com segurança. Um indicador é uma pista, não um veredito. Esta lição aborda sinais de rede e de host e como transformá-los em um achado.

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

## Erros comuns

- **Tratar tráfego regular como necessariamente malicioso.** Atualizadores e agentes de monitoramento também enviam beacons. Identifique o processo antes de decidir.
- **Classificar CPU alta como achado confirmado.** É uma pista. Correlacione-a com o nome do processo, um hash e uma conexão de rede.
- **Parar no primeiro host.** Se um notebook envia beacons, procure o mesmo destino em todos os lugares, inclusive em hosts que estão desligados agora.
- **Ignorar tráfego criptografado.** Você não consegue ler seu conteúdo, mas ainda pode medir horário, volume, destino e detalhes do certificado.
- **Confiar em um único feed.** Um IP não sinalizado por serviços de reputação não está necessariamente limpo. Invasores alugam infraestrutura nova para cada campanha.
- **Pular a linha de base.** Sem saber o que é normal, toda anomalia é apenas um palpite.

## Foco do exame

- Reconheça um indicador em uma descrição de log, pacote ou processo e classifique-o: beaconing, varredura, exfiltração, persistência, escalonamento de privilégios ou evasão.
- Decida qual fonte de dados adicional confirma ou refuta um indicador.
- Diferencie explicações provavelmente benignas de maliciosas usando linhas de base.
- Conheça portas e protocolos frequentemente abusados (445, 3389, 5985, 53, 443) e reconheça usos incomuns.
- Escolha a próxima etapa investigativa em vez de iniciar contenção com base em evidências fracas.

## Resumo

- Indicadores têm diferentes níveis de confiança. Combine evidências de rede, host e inteligência de ameaças.
- Beaconing aparece como intervalos regulares, volumes constantes e um único destino, geralmente com algum jitter.
- Sinais de host incluem processos e caminhos estranhos, nova persistência, novos privilégios e arquivos preparados para exfiltração.
- Compare sempre com uma linha de base e procure o mesmo indicador em toda a frota.
- Registre o que se sabe, o que não se sabe e qual fonte deve ser consultada em seguida.
