---
id: ccst-l-3.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.4
lang: pt-br
title: Configuração e verificação de conectividade em sistemas operacionais clientes
summary: Demonstre como configurar e verificar a conectividade de rede no Windows, Linux, macOS, Android e iOS usando utilitários do dia a dia
  e ajustes de rede sem fio.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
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
Um kit para novos colaboradores chega com um notebook Windows, uma estação Linux, um Mac emprestado do design, um telefone Android e um iPhone para testes. Cada dispositivo deve entrar no Wi-Fi do escritório, obter um endereço por DHCP, resolver o nome do servidor de arquivos e comprovar alcançabilidade antes do encerramento do chamado de entrega. As telas de configuração variam bastante. A lógica é idêntica em todos eles: conectar à rede correta, obter um endereço, confirmar o gateway, confirmar o DNS e confirmar o destino. Competência de nível inicial significa conduzir qualquer um desses sistemas pelas mesmas cinco verificações sem procurar menus idênticos.
:::

## O que você precisa saber

### As cinco verificações que nunca mudam

A primeira verificação é associação ou enlace. Em redes cabeadas, a luz de enlace e a velocidade negociada comprovam o caminho do cabo. No Wi-Fi, o cliente precisa associar-se ao identificador do conjunto de serviços (SSID) pretendido e autenticar. A segunda verificação é endereçamento. O DHCP deve fornecer endereço IPv4, máscara, gateway e servidor DNS, ou um perfil gerenciado deve fornecer ajustes equivalentes. Um endereço de fallback `169.254` no Windows sinaliza falha de DHCP mesmo quando a associação é bem-sucedida. A terceira verificação é alcançabilidade do gateway, normalmente um ping para o endereço do gateway padrão.

A quarta verificação é resolução de nomes. Faça ping no destino pelo nome. Sucesso por endereço com falha por nome isola o DNS. A quinta verificação é alcançabilidade do destino pela porta real do serviço, como navegar em uma página web interna ou abrir um compartilhamento de arquivos pelo nome. Utilitários de sistema operacional diferem, mas cada um expõe dados de endereço, dados de gateway, dados de resolvedor e ferramentas de teste. Técnicos que memorizam resultados em vez de caminhos de menu transitam entre plataformas sem atrito.

Ajustes de cliente sem fio merecem atenção antecipada. Preferência de banda, rotação de endereço privado em telefones, regras de conexão automática de VPN e certificados expirados imitam falhas de rede. Um telefone conectado à rede oculta errada com sinal forte vence a rede correta com sinal fraco na lógica do cliente em alguns padrões. Nomear a rede conectada no chamado evita horas de suposições do lado do servidor. Fotografe a tela de Wi-Fi quando um usuário não conseguir descrever o estado em termos de rede.

### Utilitários de Windows, Linux e macOS

O Windows expõe dados de endereço por meio de Configurações, exibições de rede do Painel de Controle e do comando `ipconfig`. `ipconfig` mostra endereços IPv4 e IPv6, máscaras, gateways e servidores DNS de forma compacta. `ipconfig /all` acrescenta estado do DHCP, tempos de concessão, endereço MAC e detalhes do adaptador. `ping` testa alcançabilidade por eco. `tracert` revela saltos roteados. `nslookup` consulta diretamente um servidor DNS escolhido. `netsh wlan show interfaces` informa a rede Wi-Fi conectada, banda, canal, sinal e taxas de recepção ou transmissão, sendo a forma mais rápida de confirmar que o notebook entrou na rede pretendida em uma taxa saudável.

O Linux expõe os mesmos fatos pela família de comandos `ip`. `ip address show` lista interfaces, endereços e estado de enlace. `ip route show` lista rotas padrão e conectadas. `ip neighbor show` lista endereços de camada de enlace resolvidos. `ping` envia requisições de eco ICMP com controle de contagem. `resolvectl status` em sistemas baseados em systemd mostra servidores DNS por interface, caches e domínios aprendidos. Gerenciadores gráficos de rede espelham esses fatos nos painéis de configuração. A saída de comandos pertence aos chamados porque capturas de tela de painéis são mais difíceis de comparar entre visitas.

O macOS coloca o estado da rede em Ajustes do Sistema e nos painéis de preferência de Rede, com as funções integradas de cada interface, incluindo Wi-Fi, Ethernet, VPN e adaptadores de docks. Ferramentas de terminal incluem `ifconfig` para detalhes da interface, `route -n get default` para o gateway padrão, `ping` para testes de eco e os comandos `scutil` e `networksetup` para inspeção mais profunda. Segurar a tecla Option ao abrir o menu Wi-Fi revela canal, banda e taxas negociadas nas versões compatíveis. Os nomes das plataformas variam. As cinco verificações continuam sendo a lista de checagem.

### Verificações de clientes Android e iOS

O Android mostra o nome da rede Wi-Fi conectada, detalhes de intensidade de sinal, banda de frequência, velocidade do enlace e as atribuições de endereço IP, gateway, prefixo e DNS na visualização de detalhes da conexão salva. Modo avião, fallback para dados móveis, perfis de VPN e ajustes de DNS privado por aplicativo podem redirecionar o tráfego para fora do caminho do escritório. Testar com os dados móveis temporariamente desativados comprova se o próprio caminho do Wi-Fi do escritório funciona. Regras de economia de bateria que pausam a rede em segundo plano explicam atrasos de e-mail que desaparecem enquanto a tela do telefone permanece acesa.

O iOS mostra a rede conectada, comportamento do Assistência Wi-Fi, rotação de endereço Wi-Fi privado e detalhes relacionados ao gateway em um layout menos exposto do que em sistemas desktop. Telas de Ajustes confirmam a conexão, enquanto uma página de autoteste na rede local comprova alcançabilidade a partir do dispositivo. Endereços privados rotativos são recursos normais de privacidade e devem ser diferenciados de falhas. Uma rede corporativa que autentica por endereço de hardware precisa levar a rotação em conta ou usar acesso baseado em certificado. Nomear o recurso corretamente encerra muitos escalonamentos falsos.

A sequência de suporte permanece constante entre sistemas móveis. Confirme o nome da rede. Desative caminhos de fallback para um teste. Leia o endereço e o gateway atribuídos. Alcance um host de teste local pelo endereço. Alcance-o pelo nome. Tente a aplicação real. Registre banda e sinal onde disponíveis. Escritórios filiais herdam a mesma disciplina: uma falha que acompanha um telefone é um problema de perfil do cliente, enquanto uma falha que acompanha todos os telefones em uma sala é um problema de WLAN ou gateway.

## Como funciona na prática

Execute as cinco verificações primeiro no Windows e depois espelhe-as no Linux. Capturas de pacotes são desnecessárias quando os testes de endereço, gateway, resolução e destino passam todos.

```
Windows
ipconfig /all
ping 192.168.20.1
ping fileserver
netsh wlan show interfaces

Linux
ip address show
ip route show
ping -c 4 192.168.20.1
ping -c 4 fileserver
ip -s link show
```

A saída do `ipconfig` no Windows informa adaptador, estado do DHCP, endereço, máscara, gateway e DNS. Um endereço `169.254` interromperia a sequência na verificação dois. No Linux, `ip route` mostra a rota padrão pelo mesmo gateway. Respostas do endereço do gateway comprovam as verificações de um a três. Um ping por nome bem-sucedido acrescenta a verificação quatro porque a resolução foi concluída. Estatísticas de enlace do Linux expõem contadores de erro que sugerem problemas de cabeamento ou rádio quando sobem. Os mesmos cinco vereditos agora existem em duas plataformas com dois vocabulários.

| Plataforma | Visão de endereço | Visão de gateway | Teste de nome |
| --- | --- | --- | --- |
| Windows | ipconfig e ipconfig /all | Exibido por adaptador | ping nome, nslookup |
| Linux | ip address show | ip route show default | ping nome, resolvectl status |
| macOS | Ajustes de Rede, ifconfig | route get default | ping nome, consultas no Terminal |
| Android | Detalhes da rede Wi-Fi | Campos da visão de detalhes | Navegador ou app de ping por nome |
| iOS | Ajustes e detalhes de Wi-Fi | Prova por página de teste local | Navegador por nome local |

:::predict Um notebook Windows tem um endereço e um gateway válidos. O ping pelo endereço IP funciona, mas o ping pelo nome do servidor de arquivos falha. Qual verificação deve ser feita em seguida?
Confira o servidor DNS configurado e consulte o nome. Como o teste pelo endereço IP funcionou, o caminho até o destino está operacional.
:::

:::warning Armadilhas comuns
- Testar primeiro pelo nome e declarar o DNS quebrado quando a associação nem sequer foi concluída.
- Confiar no fallback de dados móveis como prova de que o Wi-Fi do escritório funciona.
- Ignorar rotação de endereço privado e dados de banda em telefones modernos.
- Aceitar um endereço 169.254 como endereçamento atribuído.
- Registrar capturas de tela sem o texto do nome da rede, endereço ou gateway.
:::

:::exam-lens Foco no exame
- Cinco verificações: entrada na rede, endereço, gateway, resolução, destino.
- ipconfig /all acrescenta evidência de concessão DHCP no Windows.
- ip address e ip route espelham os mesmos fatos no Linux.
- Desative caminhos de fallback para um teste limpo em dispositivos móveis.
- Registre nome da rede, banda, taxa, endereço, gateway e DNS.
:::

## Resumo

- Plataformas diferem nos menus e concordam na lógica.
- Evidências de endereço separam falhas de DHCP de falhas de roteamento.
- Testes de nome isolam falhas de resolvedor após sucesso do IP.
- Detalhes sem fio evitam confusão com a rede errada.
- Um teste cabeado bem-sucedido ainda supera especulações sobre rede sem fio.
