---
id: ccst-l-5.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.5
lang: pt-br
title: Comandos show da Cisco para evidências de dispositivos
summary: Executar e interpretar comandos show básicos da Cisco, incluindo show run, show cdp neighbors, show ip interface brief, show ip route,
  show version e show mac address-table.
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Um engenheiro em uma ligação pede cinco leituras de um switch de filial antes de autorizar uma visita presencial. Resumo breve de interfaces para localizar a porta morta. Lista de vizinhos para comprovar parceiros de cabeamento. Tabela de roteamento para explicar uma sub-rede ausente. Configuração em execução para auditar a mudança. Saída de versão para confirmar a linha de software e o tempo de atividade. Cada comando responde a uma pergunta precisa. Profissionais de nível básico que conseguem executar comandos show sob orientação preservam o tempo dos especialistas e coletam evidências em que os engenheiros confiam. A natureza somente leitura dos comandos show torna seguro solicitá-los amplamente e poderosa a sua combinação.
:::

## O que você precisa saber

### Evidências de interface e de vizinhos

O comando show ip interface brief resume cada interface com endereço IP, estado operacional e estado de protocolo de linha. Up up significa que enlace e protocolo estão saudáveis. Down down geralmente significa ausência de enlace físico ou uma porta desligada administrativamente acompanhada de ausência de sinal. Up down normalmente significa que há sinal de enlace enquanto o protocolo de linha falhou, como incompatibilidade de keepalive ou encapsulamento em enlaces seriais, ou um problema de velocidade e duplex em certos meios. O texto administratively down separa desligamentos intencionais de falhas. A tabela resumida é a primeira captura que todo diagnóstico remoto solicita.

O comando show cdp neighbors lista vizinhos conectados diretamente via protocolo de descoberta da Cisco com identificador do dispositivo, interface local, porta remota, capacidade e plataforma. A evidência de vizinhos comprova adjacência física e identidade do dispositivo sem depender de etiquetas de cabos. Um switch que deveria conectar a outro switch mas lista um computador de mesa expõe erros de manobra instantaneamente. O CDP opera na camada 2 e não precisa de alcançabilidade IP. Laboratórios e locais com múltiplos fabricantes também usam vizinhos LLDP por meio do comando análogo show lldp neighbors. A ausência de vizinhos em uma porta com luz de enlace sugere descoberta desativada, um par que não fala o protocolo ou uma classe de endpoint silencioso.

Os contadores de interface ampliam a visão resumida. O comando show interfaces adiciona totais de pacotes, erros, descartes, resets e horários da última entrada ou saída. Erros de entrada crescentes em uma porta apontam para cabeamento ou módulos ópticos. Descartes de saída apontam para congestionamento. Colisões em enlaces legados half duplex apontam para incompatibilidade de duplex. Contadores antes e depois de um teste convertem impressões em taxas. Engenheiros sobem essa escada apenas até onde o sintoma exige, razão pela qual a evidência resumida vem primeiro.

### Evidências de roteamento e endereçamento

O comando show ip route imprime a tabela de roteamento com códigos marcando origens conectadas, estáticas e aprendidas dinamicamente. Gateway of last resort nomeia a rota padrão. Cada entrada traz prefixo, máscara, próximo salto ou interface de saída e os valores de distância mais métrica entre colchetes. A ordem de leitura segue a correspondência de prefixo mais longo na lógica de encaminhamento, e não a ordem de impressão. Uma sub-rede de filial ausente com rota padrão presente sugere sumarização para uma rota padrão pela qual o outro lado não consegue retornar, ou uma rota estática digitada para o próximo salto errado. Rotas conectadas comprovam apenas o endereçamento da interface, nunca saúde de ponta a ponta.

O comando show running-config imprime a configuração ativa incluindo interfaces, endereçamento, associação de VLAN, referências de listas de acesso e configurações de gerenciamento. Formas de saída seletiva existem para detalhes de seção, como seções de interface e blocos de recursos, para manter as respostas legíveis. A configuração em execução difere da configuração de inicialização salva para reinicialização. Mudanças vivem na memória em execução até serem gravadas. Auditorias comparam o estado em execução com o estado pretendido no registro de mudança. Segredos aparecem mascarados em saídas modernas, e exportações brutas ainda seguem a política de manuseio.

O comando show ip interface adiciona detalhes de endereço, máscara, helpers e endereçamento secundário por interface além da forma resumida. O show arp e as visões de vizinhos IPv6 listam mapeamentos resolvidos da camada 3 para a camada 2 em dispositivos roteados, a contraparte do lado do roteador para as tabelas MAC de switches. A configuração de endereço helper explica o DHCP entre sub-redes quando os relays funcionam. Cada comando expande uma faceta que se mostrou necessária pelo resumo breve, em vez de substituí-lo.

### Identidade, tabelas de switching e evidência de versão

O comando show version informa modelo de hardware, versão de software e nome da imagem, registro de configuração, tempo de atividade, motivo da última reinicialização e números de série. A evidência de versão define quais recursos e sintaxe de comando se aplicam. O tempo de atividade separa instabilidade crônica de um dispositivo reiniciado há cinco minutos. Códigos de motivo da última reinicialização, como falha de energia ou recarga por usuário, moldam a próxima pergunta. Resumos de licença e memória em plataformas maiores completam o quadro de identidade. Fotografar a etiqueta frontal somado a colar a saída de show version encerra discussões de identidade permanentemente.

O comando show mac address-table lista endereços MAC aprendidos com atribuições de VLAN e porta, além de entradas estáticas. Entradas dinâmicas expiram por inatividade. Entradas estáticas persistem por projeto. Endereços seguros aparecem vinculados a portas quando há port security aplicado. A solução de problemas usa a tabela para comprovar onde um dispositivo silencioso falou pela última vez e qual VLAN é dona dele. Entrada ausente para um dispositivo ativo aponta para padrões de tráfego, estouro da tabela ou desligamento por port security. A orientação do engenheiro rege qualquer ação de limpeza porque limpar tabelas causa tempestades de inundação controlada em switches movimentados.

O comando show vlan brief resume VLANs, estado e portas membros em modo de acesso. A verificação de trunks usa show interfaces trunk sob orientação do engenheiro. O estado de spanning tree aparece em resumos de show spanning-tree quando loops ou portas bloqueadas confundem os sintomas. A disciplina de nível básico é constante: execute o comando somente leitura indicado pelo engenheiro, cole a saída completa relevante, não altere nada e informe o horário e o hostname do dispositivo ao lado da evidência. A fluência nos comandos show transforma engenheiros remotos em parceiros, em vez de comandantes frustrados.

## Como funciona na prática

Colete as cinco leituras padrão de um switch de laboratório em uma sessão de console ou Secure Shell. Os cabeçalhos de saída são mostrados como formas textuais para prática de chamados.

```
Sessão de evidências do laboratório
show version
show ip interface brief
show cdp neighbors
show ip route
show mac address-table
show running-config interface gigabitethernet1/0/24
```

A saída de versão confirma modelo, linha de software e tempo de atividade antes da interpretação. O resumo de interfaces localiza portas caídas. Os vizinhos comprovam parceiros físicos. A tabela de roteamento explica a alcançabilidade de sub-redes neste dispositivo. O posicionamento na tabela MAC comprova VLAN e porta para um host conhecido. A seção em execução da interface comprova endereçamento, modo de switchport e estado de shutdown para a porta suspeita. Cinco comandos, cinco fatos independentes. Combinados, geralmente cercam a falha antes que qualquer alteração de configuração seja cogitada.

| Comando | Pergunta que responde | Campos principais | Uso imediato |
| --- | --- | --- | --- |
| show version | Qual dispositivo e software é este | Modelo, imagem, tempo de atividade, motivo de reinício | Verificação de identidade e recursos |
| show ip interface brief | Quais interfaces estão ativas | Endereço, status, protocolo | Localização de porta caída |
| show cdp neighbors | Quem está conectado fisicamente | Dispositivo, porta local, porta remota | Prova de cabeamento |
| show ip route | Para onde o tráfego vai em seguida | Prefixo, próximo salto, códigos | Diagnóstico de sub-rede ausente |
| show mac address-table | Onde os hosts foram aprendidos | MAC, VLAN, porta, tipo | Posicionamento obsoleto ou em VLAN errada |
| show running-config | O que está configurado agora | Seções de interface e recursos | Auditoria de mudança |

### Compare o estado da interface com as evidências de roteamento

O resultado de `show ip interface brief` pode mostrar se uma interface está habilitada administrativamente e se o protocolo de linha está ativo. Ele não comprova que a interface tem o endereço correto, que um vizinho está acessível ou que existe uma rota além dela. Siga o caminho descrito no chamado: identifique a porta voltada ao host, confirme a VLAN ou o contexto de endereçamento esperado nos registros aprovados e examine a tabela de roteamento para o prefixo de destino. A ausência desse prefixo é uma evidência útil, mas não identifica qual protocolo de roteamento, gateway ou política deveria fornecê-lo.

Use `show ip route` para registrar a melhor rota que o dispositivo conhece no momento e seu próximo salto ou interface de saída. Se a rota estiver ausente, compare com um dispositivo equivalente que esteja funcionando ou com o projeto aprovado e peça ao responsável pelo roteamento que verifique o anúncio de origem e a política. Se a rota existir, mas o tráfego ainda falhar, registre o próximo salto e teste a fronteira seguinte em vez de adicionar uma rota duplicada. Verifique também o caminho de retorno. As evidências do roteamento de ida, por si só, não comprovam que as respostas podem retornar ao host da filial.

Mantenha a coleta somente para leitura, a menos que uma alteração seja aprovada. Uma rota proposta pode redirecionar tráfego não relacionado ou criar assimetria se o prefixo e o próximo salto forem suposições. Salve a saída dos comandos com o nome do dispositivo, horário, host de origem e prefixo de destino. Esses campos permitem que outro técnico reproduza a observação e a compare com um registro de alteração. Use comandos de versão ou de vizinhos somente quando responderem a uma pergunta específica, como confirmar a identidade do dispositivo ou uma conexão adjacente, e não como substitutos das evidências de rota ausentes.

:::predict Um chamado de alteração informa que um host da filial não consegue acessar uma sub-rede de servidor. A interface voltada ao host está ativa, mas `show ip route` não tem uma entrada para o prefixo do servidor. O que o técnico deve coletar antes de sugerir uma alteração de rota?
Registre as saídas exatas da interface e da rota com a identidade do dispositivo e o horário. Em seguida, confirme o gateway e a origem da rota pretendidos com o responsável pela rede. Uma interface ativa comprova o estado do enlace, não o acesso a uma sub-rede remota. Não invente uma rota estática usando apenas o destino; confirme primeiro a topologia aprovada e o caminho de retorno.
:::

:::warning Armadilhas comuns
- Interpretar uma porta caída sem verificar o estado administrativo na saída resumida.
- Confiar em etiquetas de cabos acima da evidência de vizinhos.
- Ler a ordem de impressão das rotas em vez da lógica de prefixo mais longo.
- Confundir a configuração em execução com a configuração de inicialização salva.
- Limpar tabelas ou alterar configurações sem orientação do engenheiro.
:::

:::exam-lens Foco no exame
- show ip interface brief é o primeiro resumo de saúde das portas.
- Vizinhos CDP comprovam adjacência física na camada 2.
- show ip route usa códigos somados à lógica de correspondência de prefixo mais longo.
- show version fixa o contexto de modelo, software e tempo de atividade.
- Tabelas MAC vinculam hosts a VLAN e porta.
:::

## Resumo

- Comandos show somente leitura representam coleta segura de evidências.
- Resumos breves filtram quando aprofundar os detalhes de interface.
- Evidências de vizinhos auditam afirmações sobre cabeamento físico.
- Seções da configuração em execução auditam uma interface por vez.
- Cole saídas com hostname e marcação de tempo nos chamados.
