---
id: ccst-l-3.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.3
lang: pt-br
title: Dispositivos finais na rede
summary: Descreva dispositivos finais, incluindo dispositivos IoT, computadores, dispositivos móveis, telefones IP, impressoras e servidores,
  por papel e necessidades de suporte.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Um chamado de instalações lista um leitor de crachá que parou de reportar, uma impressora que sumiu da fila de impressão, um telefone sem tom de discagem e um servidor com disco com falha. Quatro dispositivos, um armário de switches, quatro caminhos de suporte diferentes. Computadores navegam e processam. Telefones transportam voz. Impressoras aceitam trabalhos. Servidores hospedam serviços compartilhados. Dispositivos de Internet das Coisas sentem e reportam com interfaces mínimas. Nomear o tipo de dispositivo final informa ao técnico quais credenciais, protocolos e peças sobressalentes se aplicam. Adivinhar desperdiça a visita, porque uma impressora não pode ser reiniciada por uma sessão de navegador que ela nunca teve.
:::

## O que você precisa saber

### Dispositivos finais humanos: computadores e dispositivos móveis

Computadores desktop e notebooks são dispositivos finais de propósito geral. Executam aplicações de usuários, armazenam dados sob regras de política e apresentam a superfície de diagnóstico mais rica: logs do sistema operacional, utilitários de rede, caches de navegador e ferramentas de segurança de endpoint. Computadores gerenciados recebem atualizações, certificados e configurações de sistemas centrais. Dispositivos pessoais na mesma LAN frequentemente recebem acesso à rede com menos controles sob políticas de BYOD (traga seu próprio dispositivo). O esforço de suporte escala com os direitos de gerenciamento. Um notebook gerenciado bloqueado e um notebook doméstico aberto exigem conversas diferentes.

Dispositivos móveis incluem telefones e tablets que se movem entre células Wi-Fi, cobertura celular e periféricos Bluetooth. Suas restrições são bateria, conectividade intermitente, consoles de gerenciamento menores e regras de energia do sistema operacional que pausam tráfego em segundo plano. A inscrição no gerenciamento de dispositivos móveis (MDM) fornece perfis de Wi-Fi, configurações de VPN, certificados e limpeza remota para dados corporativos. Um telefone que acessa o e-mail nos dados celulares enquanto falha no Wi-Fi do escritório comprovou o caminho da caixa de correio e isolou a falha para associação WLAN, certificados ou política local.

A variedade de periféricos complica ambas as classes. Docks transformam uma porta do notebook em Ethernet, monitores e dispositivos USB. Fones usam Bluetooth, áudio USB ou hardware de telefone IP. Impressoras e scanners conectam-se pela rede ou localmente via USB. Cada periférico herda o caminho de rede do dispositivo final ou falha de forma independente dele. As notas do chamado devem nomear exatamente o dispositivo em teste. A frase "a rede do computador está quebrada" esconde se a falha derrubou Ethernet, Wi-Fi, pareamento Bluetooth ou um driver de dock.

### Dispositivos finais de infraestrutura: servidores, impressoras e telefones

Servidores fornecem serviços compartilhados: compartilhamentos de arquivos, diretório, DNS, DHCP, aplicações web, bancos de dados e serviços de impressão. Múltiplos clientes dependem de cada servidor, portanto falhas de servidor se apresentam como incidentes multiusuário. O suporte a servidores acrescenta verificação de backup, monitoramento de serviços, checagem de recursos e janelas de mudança. Um servidor que responde ao ping mas falha nos logins pode ter falhas de diretório, horário ou aplicação em vez de falhas de rede. O projeto de redundância decide se a falha de um servidor causa uma indisponibilidade ou nenhum impacto.

Impressoras de rede são servidores especializados com um mecanismo de impressão acoplado. Elas escutam protocolos de impressão, mantêm trabalhos na fila, reportam estado de papel e toner e frequentemente expõem uma página web de administração. Falhas de impressão dividem-se em falhas de fila nos computadores clientes, falhas do spooler nos servidores de impressão e falhas do dispositivo na impressora. Endereçamento estático ou reservas de DHCP mantêm a localização das impressoras estável para que os usuários as encontrem após reinicializações. Uma impressora que muda de endereço todas as noites gera confusão renovável que reservas encerram de vez.

Telefones IP são dispositivos finais de voz que se registram em um sistema de controle de chamadas pela LAN ou WAN. Eles separam VLANs de voz das de dados sob os telefones de mesa, recebem energia via Power over Ethernet quando compatível e precisam de tratamento de qualidade de serviço para fluxos de voz. Um telefone sem tom de discagem pode carecer de PoE, marcação de VLAN, opções DHCP para descoberta do controle de chamadas ou credenciais de registro. Falhas de aparelho ficam restritas a uma mesa. Falhas no controle de chamadas silenciam andares inteiros. A classe do dispositivo final aponta para as primeiras verificações.

### IoT e dispositivos finais especializados

Dispositivos de Internet das Coisas incluem sensores, câmeras, leitores de crachá, termostatos, equipamentos médicos, controladores industriais, iluminação inteligente e aparelhos com interfaces de rede. Muitos executam software embarcado com funções restritas, atualizações pouco frequentes, credenciais padrão mantidas sem alteração e protocolos anteriores às expectativas modernas de segurança. Seu modelo de suporte começa pelo inventário: conhecer a lista de dispositivos, endereços, responsáveis, caminhos de atualização e posicionamento na rede antes que incidentes forcem a descoberta. Dispositivos IoT não gerenciados em VLANs de usuários representam um risco de segurança e um ponto cego de suporte.

Dispositivos finais especializados trocam generalidade por adequação. Terminais de pagamento protegem caminhos de dados de cartão, impressoras de etiquetas atendem armazéns, caixas de ponto de venda combinam papéis de computador e periférico, e reprodutores de sinalização digital reproduzem mídia em loop a partir de servidores. Contratos de suporte com o fabricante frequentemente regem essas classes. A equipe de atendimento faz a triagem por impacto, preserva logs e envolve os fabricantes com modelos exatos e versões de firmware. Fotografar etiquetas e registrar números de série poupa visitas de retorno.

Todo dispositivo final precisa de uma identidade na rede: um endereço, um nome sempre que possível, uma porta de switch ou registro de associação sem fio e um responsável. Sistemas de chamados que capturam esses campos transformam falhas repetidas em padrões. Uma falha de impressora ligada a uma única porta de switch aponta para o cabeamento. A mesma falha de impressora que se move junto com o dispositivo aponta para o dispositivo. Registros de dispositivos finais convertem relatos soltos em evidências adequadas tanto para raciocínio de cenários em exames quanto para escalonamento real ao fabricante.

## Como funciona na prática

Inventarie os dispositivos finais de um switch a partir de um PC administrativo Windows usando o cache ARP e, em seguida, relacione cada endereço a uma classe de dispositivo por teste de serviço.

```
Inventário de vizinhos no Windows
arp -a
ipconfig

Inventário de vizinhos no Linux
ip neighbor show
ip address show

Hipóteses de serviço pelo comportamento da porta
Porta 443 com página de administração: candidato a impressora ou telefone
Porta 22 aberta com banner: candidato a servidor ou IoT
Atividade na porta 5060 ou 5061: candidato a sistema de telefonia IP
```

O cache ARP ou de vizinhos lista os endereços que efetivamente falaram no enlace, incluindo impressoras e telefones que os usuários esquecem de mencionar. Uma página web de administração em uma impressora confirma a identidade mais rápido do que etiquetas de patrimônio em um armário escuro. Sistemas de telefonia anunciam sua presença por meio de tráfego de registro e configurações dedicadas de controle de chamadas. Servidores revelam papéis por nomes DNS e portas de serviço abertas. Inventarie primeiro, substitua em segundo lugar, reconfigure em terceiro. A sequência evita trocar hardware saudável por causa de uma falha de cabo.

| Classe de dispositivo final | Papel principal | Superfície típica de suporte | Pista de escopo da falha |
| --- | --- | --- | --- |
| Computador | Aplicações e dados de usuário | Logs e utilitários do SO | Um usuário ou mesa |
| Dispositivo móvel | Acesso portátil | Perfil MDM e estado de rádio | Acompanha a pessoa |
| Servidor | Serviços compartilhados | Saúde de serviços e backups | Muitos usuários ao mesmo tempo |
| Impressora | Saída impressa | Fila, spooler, página do dispositivo | Trabalhos falham, navegação funciona |
| Telefone IP | Chamadas de voz | Registro e VLAN | Tom de discagem e qualidade da chamada |
| Dispositivo IoT | Sentir, controlar, reportar | Console do fabricante, inventário | Função restrita, horários atípicos |

:::predict Evidência: chegam quatro relatos da mesma sala de equipamentos do switch: um leitor de crachá parou de enviar dados, uma impressora sumiu da fila, um telefone está sem tom de discagem e um servidor informa falha de disco. O técnico deve tratar os relatos como uma única interrupção de rede?
Não. Os sintomas apontam para funções e caminhos de suporte diferentes. Verifique a conectividade do leitor de crachá e o responsável ou suporte do fornecedor. Separe a fila ou o spooler da impressora do próprio dispositivo. Verifique a alimentação e o caminho de registro do telefone e siga o processo de incidente de armazenamento do servidor. Antes de declarar uma falha de rede compartilhada, determine se outros usuários além dos afetados por esses dispositivos também têm problemas. Registre a identificação, o endereço, o local e o escopo de cada dispositivo.
:::

:::warning Armadilhas comuns
- Tratar uma impressora como um pequeno computador com logon de propósito geral.
- Ignorar o inventário de IoT até que um dispositivo desconhecido cause um incidente.
- Depurar um aparelho telefônico quando o registro do controle de chamadas falhou no prédio inteiro.
- Deixar o DHCP renumerar impressoras toda noite em vez de reservar endereços.
- Testar a rede sem nomear qual classe de dispositivo final falhou.
:::

:::exam-lens Foco no exame
- Computadores e móveis atendem pessoas. Servidores atendem a todos.
- Impressoras apresentam filas e páginas administrativas. Telefones apresentam estado de registro.
- Dispositivos IoT exigem inventário, responsáveis e caminhos de atualização.
- Registros de dispositivos finais vinculam endereço, porta e responsável para falhas repetidas.
- O escopo da falha revela a classe do dispositivo antes que as ferramentas saiam da bolsa.
:::

## Resumo

- Nomeie a classe do dispositivo final para escolher os primeiros testes.
- O estado gerenciado define as evidências e os controles disponíveis.
- Servidores concentram o impacto. Impressoras e telefones isolam o impacto.
- O crescimento de IoT torna o inventário um dever de segurança.
- Reservas de endereço estabilizam impressoras e dispositivos especializados.
