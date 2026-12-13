---
id: cysa-l-1.3b
exam: cysa
lang: pt-br
title: 'Técnicas de análise: consultas, expressões regulares, scripts e análise de arquivos'
summary: Prática de linha de comando e SIEM para classificar logs, extrair indicadores, decodificar dados e examinar arquivos.
---

## Cenário

O log de acesso de um servidor web tem 3 GB. Alguém diz que o servidor foi sondado durante dois dias a partir de um único endereço e quer, na próxima hora, a lista de todos os URLs que retornaram 200 para esse endereço, ordenada pelo tamanho. O SIEM retém somente sete dias e a exportação é texto simples. Você pode abrir o arquivo em um editor e percorrê-lo, ou gastar cinco minutos com `grep`, `awk`, `sort` e uma expressão regular. Analistas que escrevem consultas e scripts pequenos transformam horas em minutos e conseguem repetir a análise no próximo incidente.

## O que você precisa saber

### Pesquisa e filtragem de texto

O conjunto básico de ferramentas Linux vale a pena porque funciona com qualquer log exportado:

- `grep` filtra linhas por padrão. Opções úteis: `-i` ignora maiúsculas e minúsculas, `-v` inverte a seleção, `-E` usa expressões regulares estendidas, `-c` conta resultados, `-o` imprime somente a correspondência.
- `awk` divide linhas em campos. `awk '{print $1}'` imprime o primeiro campo.
- `sort | uniq -c | sort -nr` conta e classifica valores: padrão comum para encontrar os principais comunicadores.
- `cut`, `sed`, `tr`, `head`, `tail` e `wc -l` completam o conjunto.
- `jq` interpreta JSON, atualmente o formato da maioria dos logs de nuvem e EDR.

No Windows, PowerShell oferece recursos semelhantes usando objetos: `Select-String`, `Where-Object`, `Group-Object`, `ConvertFrom-Json` e `Get-WinEvent`.

### Expressões regulares

Uma expressão regular (regex) descreve um padrão de texto. Alguns elementos atendem à maioria das tarefas de análise:

| Padrão | Significado |
| --- | --- |
| `.` | Qualquer caractere |
| `\d` | Um dígito |
| `+` | Uma ou mais ocorrências do elemento anterior |
| `*` | Zero ou mais ocorrências |
| `{n,m}` | Entre n e m repetições |
| `[a-z0-9]` | Um caractere desse conjunto |
| `^` e `$` | Início e fim da linha |
| `\|` | Alternância |
| `( )` | Agrupamento e captura |

Um padrão parecido com IPv4: `\b(?:\d{1,3}\.){3}\d{1,3}\b`. Ele também corresponde a 999.999.999.999, então encontra candidatos, não endereços válidos. Lembre-se de que os dialetos de regex variam um pouco entre `grep -E`, `grep -P`, PCRE em um SIEM e .NET no PowerShell.

### Linguagens de consulta do SIEM

Cada plataforma tem a sua: Splunk SPL, Microsoft KQL, Elastic KQL e EQL, e Sigma como formato de regras independente de fabricante. As ideias se repetem: filtrar por horário e origem, extrair campos, agregar (`stats`, `summarize`, `count by`), ordenar e definir limites. Aprenda a estrutura uma vez e depois traduza.

### Decodificação e análise de arquivos

- **Hashes.** `sha256sum file` identifica um arquivo independentemente do nome. Use hashes para pesquisar em toda a frota e consultar inteligência de ameaças.
- **Codificações.** Base64, hexadecimal, codificação de URL e XOR são camadas comuns de ofuscação. `base64 -d`, `xxd -r` e decodificadores online as revertem. Comandos PowerShell codificados usam Base64 UTF-16LE.
- **Verificação de tipo de arquivo.** `file` informa o tipo real, independentemente da extensão. Um arquivo `.pdf` que `file` identifica como executável é um sinal de alerta.
- **Strings.** `strings -n 8 sample.bin` imprime texto legível, como URLs, comandos e caminhos do registro.
- **Metadados.** `exiftool` lê autor, hora de criação e software em documentos e imagens.

### Scripts para repetibilidade

Transforme etapas frequentes em scripts Python, PowerShell ou Bash e mantenha-os no controle de versão. Um script pequeno de enriquecimento que recebe uma lista de IPs e retorna DNS reverso, ASN e uma indicação de reputação evita copiar valores em páginas web. Scripts também documentam o método, o que importa quando alguém pergunta como você chegou ao resultado. Trate segredos corretamente: chaves de API devem ficar em um cofre ou variável de ambiente, nunca no script.

## Como funciona na prática

**Tarefa:** listar os URLs solicitados por 198.51.100.9 que retornaram 200, do maior para o menor, em `access.log`. O formato Apache combined tem o IP do cliente no campo 1, o status no campo 9 e os bytes no campo 10.

```text
$ grep '^198.51.100.9 ' access.log | awk '$9 == 200 {print $10, $7}' | sort -nr | head -5
8423917 /search?q=widgets'%20OR%201=1--
912004 /export?format=csv&id=44
73122 /admin/login.php
41200 /static/app.js
2210 /robots.txt
```

A resposta maior é o URL de injeção. O endpoint de exportação vem em segundo. A tarefa levou uma linha de comando.

**Classifique endereços de origem por falhas de login** em um log auth do Linux:

```text
$ grep 'Failed password' /var/log/auth.log | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}' | sort | uniq -c | sort -nr | head
   1842 203.0.113.19
     57 198.51.100.200
      4 192.0.2.8
```

Uma origem predomina, indicando tentativa de força bruta. Depois verifique se ela teve êxito:

```text
$ grep 'Accepted' /var/log/auth.log | grep 203.0.113.19
```

Um resultado vazio é uma boa notícia. Uma linha nesse resultado altera a severidade do incidente.

**Analise logs JSON da nuvem.** Eventos no estilo CloudTrail com `jq`:

```text
$ jq -r '.Records[] | select(.eventName=="CreateAccessKey") | [.eventTime,.userIdentity.arn,.sourceIPAddress] | @tsv' trail.json
2026-11-23T03:12:09Z  arn:aws:iam::123456789012:user/backup-svc  203.0.113.88
```

Uma access key criada para uma conta de serviço a partir de um IP desconhecido às 03:12 merece escalonamento.

**Consulta SIEM** que mede o uso de PowerShell codificado por host, no estilo KQL:

```text
DeviceProcessEvents
| where FileName =~ "powershell.exe" and ProcessCommandLine has_any ("-enc", "-EncodedCommand")
| summarize runs=count(), first=min(Timestamp), last=max(Timestamp) by DeviceName, InitiatingProcessFileName
| order by runs desc
```

**Pequeno script Python** que extrai e desfaz a neutralização de indicadores em um relatório de texto:

```text
import re, sys
text = sys.stdin.read()
ips = sorted(set(re.findall(r'\b(?:\d{1,3}\.){3}\d{1,3}\b', text)))
for ip in ips:
    print(ip.replace('.', '[.]'))
```

Desfazer a neutralização (`203[.]0[.]113[.]50`, `hxxp://`) evita cliques acidentais ao colar indicadores em chamados.

## Escolha de técnica

| Necessidade | Técnica | Cuidado |
| --- | --- | --- |
| Examinar rapidamente um arquivo exportado | grep, awk, sort | Aspas, localidade e posição dos campos variam conforme o formato do log |
| Repetir uma busca no SIEM | Consulta salva ou regra de detecção | Desempenho em intervalos de tempo amplos |
| Extrair campos de JSON | jq ou ConvertFrom-Json | Arrays aninhados |
| Identificar um arquivo | hash, `file`, strings | Amostras compactadas ou criptografadas |
| Decodificar ofuscação | base64, hex, regex | Camadas múltiplas, conjunto de caracteres incorreto |
| Repetir em muitos itens | Script | Segredos, limites de taxa, tratamento de erros |

## Erros comuns

- **Supor a posição dos campos.** Confirme o formato do log antes de usar `$9` ou `$10`. Formatos personalizados alteram as posições.
- **Usar expressões regulares muito abrangentes.** Um padrão que corresponde a texto demais gera falsos resultados. Teste com uma amostra pequena e use âncoras quando possível.
- **Executar amostras para ver o que acontece.** Use `strings`, `file` e uma sandbox. Nunca dê duplo clique em uma estação de trabalho.
- **Colar indicadores ativos.** Desfaça a neutralização de URLs e IPs em chamados e chats.
- **Editar a única cópia de uma evidência.** Trabalhe em uma cópia e registre o hash do original.
- **Deixar credenciais em scripts.** Revogue qualquer chave que tenha sido incluída em um repositório compartilhado.

## Foco do exame

- Leia um comando ou consulta curta e explique o que retorna.
- Escolha a técnica adequada para extrair, contar, decodificar ou identificar dados de logs.
- Explique por que hashes, verificações de `file` e análise de strings são primeiras etapas seguras para arquivos desconhecidos.
- Reconheça trechos de regex para endereços IP, domínios e hashes.
- Descreva o valor de scripts e consultas versionadas para análises consistentes e repetíveis.

## Resumo

- Algumas ferramentas de texto respondem rapidamente à maioria das perguntas sobre logs.
- Regex encontra padrões; teste-a, use âncoras e espere falsos resultados.
- Linguagens de SIEM variam, mas a estrutura compartilhada é filtrar, extrair, agregar e ordenar.
- Calcule o hash, identifique e examine arquivos antes de executá-los.
- Automatize o trabalho repetido, mantenha os scripts no controle de versão e proteja os segredos.
