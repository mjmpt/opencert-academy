---
id: ccst-l-1.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.5
lang: pt-br
title: Aplicações e protocolos
summary: Descreva TCP, UDP, FTP, SFTP, TFTP, HTTP, HTTPS, DHCP, DNS, ICMP e NTP por função, transporte, porta e confiabilidade.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc9110.txt
  title: HTTP Semantics (RFC 9110)
  checked: 2026-12-09
  expect:
  - Hypertext Transfer Protocol
  - HTTP semantics
- url: https://www.rfc-editor.org/rfc/rfc959.txt
  title: File Transfer Protocol (RFC 959)
  checked: 2026-12-09
  expect:
  - File Transfer Protocol
  - data connection
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
- url: https://www.rfc-editor.org/rfc/rfc5905.txt
  title: Network Time Protocol Version 4 (RFC 5905)
  checked: 2026-12-09
  expect:
  - Network Time Protocol
  - synchronization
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
Um usuário relata que a unidade compartilhada funciona, páginas web carregam devagar, o relógio da impressora atrasa em minutos e um notebook novo mostra um endereço começando com 169.254. Cinco reclamações parecem desconexas até que os nomes dos protocolos as organizem. A unidade compartilhada usa serviços de arquivo sobre TCP. Páginas web usam HTTP sobre TCP, protegidas como HTTPS. Desvio de horário aponta para NTP. Um endereço em 169.254.0.0/16 sinaliza falha de DHCP e endereçamento automático local. Cada protocolo tem uma função, um transporte e portas comuns. O suporte de nível inicial consiste em grande parte em reconhecer qual serviço nomeado é dono do sintoma.
:::

## O que você precisa saber

### Escolhas de transporte: confiabilidade TCP versus velocidade UDP

O TCP fornece um fluxo de bytes confiável e orientado à conexão. Os endpoints concluem um handshake de três vias, números de sequência ordenam o fluxo, confirmações (acknowledgements) confirmam o recebimento, segmentos perdidos são retransmitidos e controles de fluxo e congestionamento regulam o envio. O TCP atende tráfego web, transferência de arquivos, envio de e-mail, shell seguro e qualquer serviço em que bytes ausentes corrompam o resultado. O custo é sobrecarga e espera na fila (head of line blocking): um segmento perdido pode atrasar dados posteriores até a retransmissão chegar, porque a aplicação receptora espera os bytes em ordem.

O UDP fornece datagramas sem conexão, sem handshake, sem retransmissão e sem garantia de ordenação. O tamanho do cabeçalho é pequeno e a latência é previsível, o que atende consultas DNS, DHCP, NTP, mídia em streaming, voz e jogos online. Aplicações que precisam de confiabilidade sobre UDP devem implementá-la por conta própria ou tolerar perdas ocasionais. O DNS usa principalmente a porta UDP 53 para consultas curtas e muda para TCP em respostas grandes ou transferências de zona. Ofertas e requisições DHCP trafegam em broadcast UDP. O NTP usa a porta UDP 123 com carimbos de data e hora trocados nas duas direções.

Um reflexo útil de exame associa cada aplicação ao seu transporte. FTP, SFTP, HTTP, HTTPS, SSH e SMTP rodam sobre TCP. DNS, DHCP, TFTP, consultas SNMP, NTP, mídia RTP e ferramentas baseadas em ICMP têm perfil de datagrama, com o próprio ICMP operando ao lado do IP em vez de dentro do TCP ou UDP. O TFTP é a exceção instrutiva entre os nomes de transferência de arquivos: apesar de transferir arquivos, ele usa a porta UDP 69 e troca recursos por simplicidade, razão pela qual aparece em contextos de inicialização e configuração de dispositivos.

### Protocolos de transferência de arquivos e web

O FTP é um protocolo mais antigo de transferência de arquivos que usa a porta TCP 21 para controle e conexões separadas para dados. Ele envia credenciais e conteúdo de arquivos sem criptografia, a menos que uma variante segura explícita seja adicionada. SFTP é um protocolo diferente com nome parecido. O SFTP roda como um subsistema do SSH sobre a porta TCP 22 e criptografa credenciais e dados. O FTPS envolve o FTP em TLS e é uma terceira variante. Opções de exame exploram os nomes quase idênticos. Associe a propriedade de segurança: FTP simples expõe dados, SFTP protege transferência de arquivos dentro do SSH e FTPS protege FTP com certificados.

O HTTP é o protocolo de transferência web definido por semântica para requisições e respostas, métodos como GET e POST, códigos de status e cabeçalhos. O HTTP simples usa a porta TCP 80 e carrega conteúdo legível por qualquer dispositivo no caminho. O HTTPS envolve o HTTP em TLS sobre a porta TCP 443, autenticando o servidor com um certificado e criptografando a troca. Um aviso de certificado no navegador aponta para problemas de identidade HTTPS, não para falhas Ethernet. Redirecionamentos da porta 80 para a porta 443 são comportamento normal de site, enquanto uma regra bloqueando a porta 443 gera falha de conexão depois que DNS e roteamento tiveram sucesso.

Tarefas de suporte em transferência de arquivos seguem portas de protocolo. Um firewall permitindo a porta 22 e bloqueando a porta 21 interrompe o FTP enquanto o SFTP funciona. Conexões de dados FTP em modo passivo versus ativo complicam regras de firewall porque canais de dados usam portas e direções adicionais. O TFTP não exige autenticação nem criptografia, então seu nicho restante é o provisionamento local confiável de dispositivos. Orientações de suporte nunca devem enviar credenciais de produção por FTP simples ou TFTP quando transferência gerenciada por SFTP ou HTTPS estiver disponível.

### Protocolos de infraestrutura por trás de cada sintoma

O DHCP atribui endereço IP, máscara de sub-rede, gateway padrão e endereços de servidor DNS aos clientes automaticamente. A troca clássica é Discover, Offer, Request, Acknowledgement, frequentemente ensinada como DORA. Um cliente que falha em obter uma concessão (lease) pode configurar um endereço link-local 169.254 no IPv4. Esse endereço alcança apenas pares do enlace local, quando alcança, e explica um notebook que parece cabeado mas não alcança nada além do próprio segmento. Temporizadores de renovação normalmente atualizam concessões antes do vencimento, portanto perda intermitente de endereço pode seguir falhas no servidor DHCP ou no relay.

O DNS transforma nomes em endereços e mantém muitos tipos de registros. Registros A e AAAA retornam endereços IPv4 e IPv6. Registros CNAME criam apelidos de um nome para outro. Registros MX nomeiam servidores de e-mail. Registros PTR dão suporte a consultas reversas. Navegadores armazenam respostas em cache, sistemas operacionais armazenam respostas em cache e servidores armazenam respostas em cache, cada um com um tempo de vida (TTL). Um ping por endereço IP que funciona enquanto um ping por nome falha isola o DNS. Um ping por nome que resolve para o endereço errado aponta para cache, edições no arquivo hosts ou configurações incorretas de resolvedor.

O ICMP transporta mensagens de erro e diagnóstico ao lado do IP. Echo Request e Echo Reply alimentam o ping. Mensagens Time Exceeded ajudam o traceroute a revelar saltos. Códigos Destination Unreachable explicam problemas de rede, host e porta. Firewalls frequentemente limitam o ICMP, então o silêncio é evidência fraca. O NTP mantém relógios alinhados usando a porta UDP 123 e servidores hierárquicos chamados estratos. Desvio de relógio quebra validação de certificados, correlação de logs, declarações de autenticação e carimbos de tempo de arquivos. Um computador adiantado por minutos pode rejeitar certificados HTTPS válidos porque o navegador acredita que o certificado ainda não é válido ou já expirou.

## Como funciona na prática

A partir de um notebook Windows, teste resolução de nomes, tráfego de eco e atribuição de endereço. Os resultados separam DNS, tratamento de ICMP e estado do DHCP.

```
Verificações no Windows
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 printer.local
nslookup fileserver
w32tm /query /status
```

O ping ao gateway testa a alcançabilidade IP local. O ping a printer.local testa o nome mais o endereço resolvido. O nslookup consulta diretamente um servidor DNS e mostra qual servidor respondeu, separando problemas de cache do resolvedor de problemas de dados do servidor. ipconfig /all mostra se o DHCP forneceu endereço, gateway e servidor DNS, ou se o adaptador recuou para 169.254. A consulta de relógio revela o estado de sincronização, o que importa quando certificados HTTPS parecem inválidos. Um chamado, quatro protocolos, quatro vereditos separados.

| Serviço | Transporte | Porta comum | Função principal |
| --- | --- | --- | --- |
| HTTP | TCP | 80 | Transferência web simples |
| HTTPS | TCP com TLS | 443 | Transferência web criptografada |
| FTP | TCP | 21 controle | Transferência antiga de arquivos |
| SFTP | TCP SSH | 22 | Transferência criptografada de arquivos |
| TFTP | UDP | 69 | Transferência local simples de arquivos |
| DHCP | UDP | 67 e 68 | Atribuição de endereços |
| DNS | UDP na maioria, TCP quando necessário | 53 | Resolução de nomes |
| ICMP | Ao lado do IP | Sem porta | Erros e eco |
| NTP | UDP | 123 | Sincronização de relógio |

### Análise guiada de chamado: associe cada sintoma ao respectivo serviço

O endereço 169.254 é o indício mais forte de que o notebook não obteve sua configuração DHCP habitual. Portanto, verifique primeiro o estado do enlace e os detalhes da concessão, em vez de tentar corrigir a impressora ou o navegador. A unidade compartilhada e as páginas da web usam protocolos de aplicação baseados em TCP, mas seu desempenho pode ter causas diferentes. Uma página lenta, por si só, não prova que o TCP está com problemas. O relógio da impressora aponta para a configuração ou a acessibilidade do NTP. Compare o horário dela com a fonte de tempo configurada. Confirme se o nome da unidade compartilhada é resolvido e se o ponto de extremidade do serviço de arquivos está acessível antes de testar as permissões do usuário. Para o acesso à web, diferencie a consulta de DNS da conexão com o serviço HTTPS. Registre qual protocolo e serviço esperado correspondem a cada verificação. O nome de um protocolo ajuda a delimitar a área da falha, mas o técnico ainda precisa observar um resultado naquele limite. Essa sequência evita agrupar sintomas sem relação em um incidente vago de “rede” e fornece à próxima equipe de suporte um registro reproduzível.

:::predict Um notebook novo tem um endereço 169.254, o relógio da impressora está errado e os usuários relatam lentidão nas páginas. Qual sintoma deve ser investigado primeiro e por quê?
Comece pelas evidências da concessão DHCP e do enlace do notebook, pois 169.254.0.0/16 indica endereçamento automático local após a falha na obtenção da configuração habitual. Acompanhe separadamente o horário da impressora em relação ao NTP e divida o acesso à web entre a consulta de nomes e o tempo de conexão HTTPS, em vez de tratar tudo como uma única falha.
:::

:::warning Armadilhas comuns
- Confundir SFTP com FTPS, ou presumir que FTP criptografa o tráfego.
- Tratar o ICMP como um serviço TCP ou UDP com número de porta.
- Chamar um endereço 169.254 de endereço roteado de internet.
- Culpar servidores web por erros de certificado causados por relógios dessincronizados.
- Interpretar um ping falho como prova de que o DNS está quebrado quando o ping por IP também falha.
:::

:::exam-lens Foco no exame
- TCP é confiável e ordenado. UDP é sem conexão e de baixa sobrecarga.
- FTP é transferência simples em TCP, SFTP é transferência via SSH na porta 22, TFTP é UDP porta 69.
- HTTP porta 80 é simples, HTTPS porta 443 adiciona TLS.
- DHCP fornece dados de endereço. DNS fornece nomes. ICMP fornece erros e eco. NTP fornece hora.
- Saiba de cor as portas 53, 67 e 68, 69, 80, 123, 443 e 22.
:::

## Resumo

- O reconhecimento de protocolos mapeia sintomas para responsáveis rapidamente.
- Sucesso no ping por IP com falha por nome isola o DNS.
- Falha no DHCP frequentemente deixa um endereço link-local 169.254.
- A saúde do relógio sustenta a confiança em HTTPS e nos logs.
- A segurança na transferência de arquivos depende de FTP versus SFTP versus FTPS.
