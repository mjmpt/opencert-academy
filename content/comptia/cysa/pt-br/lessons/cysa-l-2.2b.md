---
id: cysa-l-2.2b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.2
lang: pt-br
title: Leitura de saídas do nmap, scanners web e ferramentas de postura na nuvem
summary: Como interpretar resultados de mapeadores de rede, achados de scanners de aplicações web e relatórios de configurações incorretas na
  nuvem.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
- url: https://csrc.nist.gov/glossary/term/false_positive
  title: False positive (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - false positive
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
Você recebe três saídas no mesmo dia: uma execução de mapeador de rede contra uma nova sub-rede, um relatório de scanner web do portal de clientes e um relatório de postura na nuvem de uma assinatura criada recentemente. Cada ferramenta usa uma linguagem própria. Equipes que leem somente a página de resumo corrigem o que a ferramenta destaca e ignoram a frase importante nas evidências. Esta lição ensina a interpretar cada tipo de saída e encontrar a decisão necessária.
:::

## O que você precisa saber

### Saída de mapeador de rede

Nmap é o scanner de portas e identificador de serviços open source mais conhecido. Uma execução típica identifica portas abertas, nomes e versões de serviços e, opcionalmente, o sistema operacional e resultados de scripts.

Estados de portas:

| Estado | Significado |
| --- | --- |
| open | Um serviço aceita conexões |
| closed | O host respondeu, mas nenhum serviço está escutando |
| filtered | As sondas foram descartadas, geralmente por um firewall |
| open|filtered | Não é possível determinar, geralmente em UDP |

Opções frequentes: `-sS` (varredura TCP SYN), `-sT` (varredura de conexão), `-sU` (UDP), `-sV` (versão do serviço), `-O` (estimativa do sistema operacional), `-A` (vários recursos juntos), `-p-` (todas as 65.535 portas TCP), `-sC` (scripts padrão), `-oA name` (gravar todos os formatos), `-Pn` (pular descoberta de host quando ICMP é bloqueado).

### Saída de scanner de aplicação web

Scanners web, como OWASP ZAP, Burp Suite, Nikto e ferramentas DAST comerciais, percorrem a aplicação, enviam solicitações preparadas e avaliam as respostas. Os achados costumam mostrar nome do alerta, nível de risco e confiança, URL e parâmetro, string enviada e evidência da resposta. As categorias correspondem a áreas do OWASP Top 10, como injeção, falhas de controle de acesso, falhas criptográficas, configurações incorretas e componentes vulneráveis.

Detalhes importantes:

- **Confiança** indica o grau de certeza da ferramenta. Um `<script>` refletido na resposta é uma pista forte de cross-site scripting. Uma pequena diferença no tempo de resposta é fraca.
- **Varredura autenticada** alcança páginas atrás de login, onde está a maior parte da lógica de negócio. Uma varredura sem autenticação de um portal talvez teste somente a página de login.
- **Cobertura.** O que o crawler conseguiu acessar? Uma aplicação de página única com chamadas API pode não ser detectada sem uma definição de API ou tráfego gravado.
- **Cabeçalhos de segurança ausentes** (`Content-Security-Policy`, `Strict-Transport-Security`, `X-Content-Type-Options`) são achados comuns de baixo risco, mas os dois primeiros importam em aplicações sensíveis.

### Saída de postura na nuvem

Ferramentas CSPM e ferramentas open source, como Prowler, ScoutSuite e serviços do próprio provedor, verificam configurações em relação a práticas e benchmarks: armazenamento público, volumes sem criptografia, políticas IAM amplas demais, logs desativados e grupos de segurança abertos à internet. A maioria dos resultados trata de configurações incorretas, não de CVEs. Para cada achado, leia o ID do recurso, conta ou assinatura, região, verificação, evidência (a configuração real) e recomendação.

Priorize conforme a exposição e os dados. Um bucket público com exportações de clientes é mais urgente que uma tag ausente.

### Elementos a extrair

Independentemente da ferramenta, responda a cinco perguntas: qual ativo, qual problema, qual evidência, qual gravidade neste contexto e qual correção.

## Como funciona na prática

**Nmap.** Examine a nova sub-rede.

```text
$ nmap -sS -sV -p- -T4 --open -oA new-subnet 10.20.30.0/24

Nmap scan report for 10.20.30.15
PORT      STATE SERVICE  VERSION
22/tcp    open  ssh      OpenSSH 8.9p1 Ubuntu 3ubuntu0.6
80/tcp    open  http     nginx 1.18.0
3306/tcp  open  mysql    MySQL 8.0.35
Service Info: OS: Linux

Nmap scan report for 10.20.30.22
PORT      STATE    SERVICE      VERSION
135/tcp   open     msrpc        Microsoft Windows RPC
445/tcp   open     microsoft-ds
3389/tcp  open     ms-wbt-server Microsoft Terminal Services
5985/tcp  filtered wsman
```

Interpretação: o host .15 expõe MySQL (3306) em um servidor web. Um banco de dados escutando em toda a sub-rede é um problema de arquitetura mesmo que nenhuma CVE se aplique. Restrinja-o ao localhost ou ao servidor da aplicação. O host .22 é uma máquina Windows com SMB e RDP acessíveis. Isso é esperado nesta sub-rede? Compare com o desenho do firewall. A porta `5985` aparece como filtrada, o que indica que algo bloqueia WinRM, talvez regras do firewall do host. Documente o resultado, sem assumir nada.

**Scanner web.** Trecho de um relatório ZAP:

```text
Alert: SQL Injection  Risk: High  Confidence: Medium
URL: https://portal.example.com/orders?customer=1042
Parameter: customer
Attack: 1042' AND '1'='1
Evidence: HTTP/1.1 200 OK (response differs from baseline by 3,812 bytes)
Alert: Content Security Policy Header Not Set  Risk: Medium  Confidence: High
Alert: Cookie without Secure Flag  Risk: Low  Confidence: Medium
```

A injeção SQL tem confiança média. Reproduza com uma solicitação manual usando uma condição verdadeira e outra falsa, `' AND '1'='1` e `' AND '1'='2`, e compare as respostas. Se a diferença for consistente, provavelmente a falha é real. Envie as evidências aos desenvolvedores com o parâmetro vulnerável e a correção: consultas parametrizadas. O cabeçalho CSP ausente é um achado real e barato de corrigir, mas tem prioridade inferior à injeção.

**Postura na nuvem.** Uma linha do relatório:

```text
Check: s3_bucket_public_access  Severity: critical  Status: FAIL
Resource: arn:aws:s3:::acme-exports-prod   Region: eu-west-1
Detail: Block Public Access disabled; bucket policy grants s3:GetObject to Principal "*"
```

Confirme quais objetos estão no bucket e quem é o responsável. Se houver exportações de clientes, trate como possível exposição de dados. Antes de corrigir, consulte os logs de acesso para identificar leituras por endereços desconhecidos. Se fechar o bucket sem verificar, perde a resposta à pergunta “alguém acessou?”. Depois, corrija habilitando Block Public Access e removendo o principal wildcard.

**Conecte os três achados.** Um banco exposto na sub-rede, um parâmetro injetável no portal que se comunica com esse banco e um bucket público com exportações formam uma cadeia: um invasor pode chegar aos dados por qualquer um desses caminhos. Apresente-os como uma única narrativa de risco.

### Qual saída responde a cada pergunta

| Pergunta | Saída a consultar |
| --- | --- |
| O que está acessível na rede? | Resultados da varredura de portas |
| Uma versão de serviço é vulnerável? | Varredura autenticada, não somente o banner |
| Um invasor pode injetar dados neste formulário? | Achado DAST e prova manual |
| Este recurso de nuvem está exposto? | Relatório de postura e depois logs de acesso |
| A correção funcionou? | Nova varredura com o mesmo método |

### Exemplo resolvido: conciliar três visões do scanner

Um chamado de alteração informa que um portal de clientes foi movido para trás de um balanceador de carga no mês passado. Uma varredura de rede ainda lista o antigo host da aplicação como acessível em uma porta de gerenciamento. Separadamente, um scanner web relata a ausência de um cabeçalho de segurança no portal público, enquanto a ferramenta de postura na nuvem sinaliza um bucket de armazenamento de objetos como publicamente legível. São três observações distintas. Reuni-las em um único chamado genérico de “exposição crítica” obscureceria a responsabilidade e as evidências.

Primeiro, verifique a identidade do ativo e o horário. Compare nome do host, endereço, horário da varredura e inventário. Pergunte ao responsável pela plataforma se o host antigo foi desativado ou mantido para administração. Valide o acesso a partir do segmento de teste aprovado e revise a regra atual do firewall. Se o host deve ser acessível somente pela rede de gerenciamento, documente esse escopo e verifique as restrições de origem. Não deduza exposição pública a partir de uma varredura feita dentro dessa rede.

Em seguida, reproduza a constatação web na URL atual do portal e registre a resposta afetada. A ausência de cabeçalho pode ser um problema real de configuração, mas o impacto depende da aplicação e dos dados que ela processa. Envie a observação ao responsável pelo site com a página exata e a evidência da resposta. Para o bucket, examine a política de acesso efetiva e os registros recentes por ferramentas administrativas autorizadas. Confirme se o acesso público está habilitado, se os objetos contêm dados de negócios e se o scanner identificou a conta e a região corretas.

Crie registros separados com os mesmos campos: ativo, ferramenta de origem, horário, ponto de observação do teste, condição observada, responsável e estado da validação. Peça a cada responsável que confirme a finalidade de negócio e a exposição. Faça nova varredura após uma alteração aprovada, com método comparável. Um resultado que desapareceu só é útil se a nova varredura cobriu o mesmo ativo e caminho. Se o scanner não alcançar o recurso após a alteração, verifique acesso e escopo antes de encerrar o problema. Assim, a cadeia entre observação e decisão permanece clara sem tratar um rótulo do scanner como prova de impacto.

:::predict Um scanner relata uma interface administrativa exposta, mas o responsável afirma que ela só é acessível a partir de uma sub-rede de gerenciamento. O que o analista deve verificar antes de atribuir a gravidade?
Compare o alvo e a rota do scanner com o diagrama de rede aprovado, verifique as regras do firewall e dos grupos de segurança na nuvem e confirme a interface de um ponto autorizado. A constatação continua sem confirmação até que a exposição possa ser reproduzida e a identidade do ativo esteja clara. Um banner não comprova uma versão vulnerável, e um endereço privado não prova isolamento. Registre evidências, local do teste e incertezas restantes para apoiar uma decisão fundamentada.
:::

:::warning Erros comuns
- **Ler somente a coluna de severidade.** A evidência determina se o achado é real.
- **Tratar filtered como closed.** Filtered significa que algum dispositivo bloqueou a sonda. O serviço ainda pode existir.
- **Usar somente uma configuração de tempo e portas.** `-T4` é rápido, mas pode não encontrar serviços em uma rede lenta. Varreduras padrão também ignoram muitas portas. Use `-p-` para descoberta.
- **Corrigir configuração incorreta na nuvem antes de verificar o acesso.** Preserve os logs, analise-os e depois corrija.
- **Confiar em achados de baixa confiança sem validação.** Reproduza o resultado ou marque como não confirmado.
- **Omitir os limites de uma varredura sem autenticação.** Informe o que o scanner não conseguiu acessar.
:::

:::exam-lens Foco do exame
- Interprete estados de portas e saídas de serviços do nmap e explique suas implicações.
- Avalie um achado de scanner web conforme confiança, evidência e validação manual.
- Reconheça categorias de configurações incorretas na nuvem e a ordem das ações diante de possível exposição.
- Relacione achados separados em um caminho de ataque.
- Escolha a etapa de validação que confirma ou refuta um resultado.
:::

## Resumo

- Interprete estados de portas, strings de versão e resultados filtered de um mapeador.
- Achados de scanners web exigem avaliação de confiança, cobertura autenticada e reprodução manual.
- Achados de postura na nuvem descrevem configurações, priorizadas pela exposição e pelos dados.
- Pergunte qual é o ativo, o problema, a evidência, a gravidade no contexto e a correção.
- Relacione achados em caminhos de ataque para explicar o risco.
