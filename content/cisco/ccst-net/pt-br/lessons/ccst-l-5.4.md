---
id: ccst-l-5.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.4
lang: pt-br
title: Métodos de acesso a dispositivos de rede
summary: Diferenciar RDP, SSH, telnet, VPN, console, NMS, gerenciamento em nuvem e acesso via script para coleta de dados de dispositivos.
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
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
A tela de monitoramento mostra um roteador de filial em vermelho. O técnico presencial tem um notebook, um cabo azul de console, um celular com aplicativo de gerenciamento e credenciais para vários caminhos de acesso. Qual porta deve se abrir primeiro e qual porta nunca deve se abrir em uma rede alcançável? A escolha do método de acesso é uma decisão de segurança e confiabilidade tomada em segundos. O Secure Shell criptografa o gerenciamento. O telnet envia a mesma conversa em texto claro. O console funciona quando a rede não funciona. VPNs transportam caminhos privados sobre redes públicas. Plataformas de gerenciamento coletam evidências sem bater de porta em porta dispositivo por dispositivo.
:::

## O que você precisa saber

### Acesso interativo: SSH, telnet, RDP e console

O Secure Shell, SSH, fornece acesso remoto criptografado à linha de comando na porta TCP 22. A autenticação usa senhas ou chaves públicas, chaves de host provam a identidade do servidor e a sessão transporta comandos e subsistemas de transferência de arquivos sob criptografia. O SSH é o caminho padrão de administração para roteadores, switches, servidores e sistemas Linux. Avisos de chave de host devem ser verificados por um canal confiável porque defendem contra personificação. Algoritmos desativados ou fracos pertencem à lista de remediação durante auditorias de dispositivos.

O telnet antecede o SSH com serviço de terminal remoto na porta TCP 23 e sem criptografia. Credenciais e comandos atravessam a rede legíveis por qualquer ouvinte. O telnet sobrevive em cantos de dispositivos legados e exercícios de laboratório. A orientação de produção desativa o telnet onde quer que o SSH exista. Questões de exame tratam a disponibilidade de telnet como uma não conformidade a remediar, não como uma opção neutra. O Remote Desktop Protocol, RDP, transporta sessões gráficas de área de trabalho para sistemas Windows tipicamente na porta TCP 3389. O RDP atende consoles de servidores e estações, consome mais largura de banda do que um shell e exige autenticação em nível de rede mais disciplina de gateway quando exposto.

O acesso via console é local e fora de banda. Uma conexão de console serial ou USB alcança a linha de comando independentemente do estado de IP, roteamento ou quedas vizinhas. O trabalho via console recupera dispositivos que não podem ser alcançados por nenhum caminho de rede. A presença física ou um servidor de terminal concede esse acesso remotamente em data centers. Cabos de console, portanto, vivem no kit de rack. O caminho é lento e manual, razão exata pela qual continua sendo a última porta confiável quando todas as portas de rede estão fechadas.

### Caminhos de rede: VPN, jump hosts e redes de gerenciamento

Uma rede privada virtual estende um caminho de rede privada através de uma rede compartilhada usando encapsulamento e criptografia. VPNs site a site unem LANs de filiais como um circuito privado. VPNs de acesso remoto dão a usuários individuais um caminho gerenciado para recursos organizacionais a partir de redes não confiáveis. Projetos baseados em IPsec e TLS dominam, com IKEv2 e variantes modernas de TLS comuns nos produtos atuais. O tunelamento dividido envia tráfego selecionado pelo túnel enquanto outro tráfego sai localmente. O tunelamento completo envia quase tudo pelo túnel. Questões de método de acesso devem indicar qual escopo de túnel se aplica.

Jump hosts e bastions concentram a administração por meio de um sistema endurecido com autenticação forte, registro em log e regras de firewall. Engenheiros se conectam a partir do jump host para os dispositivos, de modo que as portas de gerenciamento dos dispositivos nunca ficam expostas diretamente às redes de usuários. Redes de gerenciamento fora de banda transportam interfaces de administração de dispositivos em infraestrutura separada que sobrevive a falhas do tráfego principal. Listas de controle de acesso restringem ainda mais quais origens podem abrir SSH ou interfaces web de gerenciamento. A defesa em profundidade para gerenciamento espelha as boas práticas de outras áreas.

Plataformas de gerenciamento em nuvem, como controladores baseados em painel, registram dispositivos de saída para as nuvens dos fabricantes. Técnicos ganham acesso por navegador para configuração, monitoramento e topologia sem aberturas de entrada no firewall. Modelos no estilo Meraki popularizaram essa abordagem. Os compromissos incluem dependência de assinatura, disponibilidade da nuvem e questões de residência de dados. O registro de saída resolve muitos problemas de travessia de NAT para os locais. O acesso local via console continua sendo o recurso de reserva quando caminhos para a nuvem falham. Nomear o plano de gerenciamento nos registros de mudança evita confusão durante quedas.

### Coleta automatizada: NMS, scripts e telemetria

Sistemas de gerenciamento de rede consultam dispositivos para obter estado de interfaces, dados de roteamento, valores ambientais e alarmes usando protocolos como SNMP, com traps ou informs enviando notificações de eventos. A coleta produz evidências de tendência: picos de utilização, taxas de erro e históricos de oscilação que visitas pontuais deixam passar. O encaminhamento de Syslog transmite logs de dispositivos para coletores visando correlação. A telemetria de fluxo exporta registros de tráfego para análise de conversas. Evidências de NMS respondem perguntas sobre quando algo ocorreu, enquanto sessões interativas respondem apenas no tempo presente.

Scripts automatizam verificações repetitivas de coleta e configuração. Scripts em Secure Shell que reúnem saídas de comandos show em toda uma frota substituem um fim de semana de logins manuais. Sistemas de gerenciamento de configuração aplicam estados aprovados e relatam desvios. Controladores orientados por API expõem acesso programático que os scripts consomem. A qualidade da automação depende do tratamento de credenciais, revisão de mudanças e planos de reversão. Um script que faz login com senhas compartilhadas em todo um local escala um vazamento de credencial com a mesma eficiência com que escala o trabalho. Cofres de senhas e credenciais por dispositivo pertencem ao projeto.

A escolha de um método segue alcançabilidade, sensibilidade e escala. Console quando a rede estiver fora do ar ou a identidade não estiver comprovada. SSH por meio de um jump host para trabalho interativo em produção. VPN ou intermediação zero trust para acesso humano remoto através de caminhos não confiáveis. Consulta por NMS para evidência contínua. Scripts para repetição em toda a frota com revisão. Telnet praticamente nunca em redes de produção alcançáveis. O exame valoriza essa hierarquia em forma de cenários.

## Como funciona na prática

Colete o mesmo estado do dispositivo por dois caminhos: console primeiro quando o acesso de gerenciamento estiver sob suspeita e depois Secure Shell para saída repetível via script.

```
Padrão de recuperação pelo console
Conecte o cabo USB do console
Abra o terminal com as configurações seriais do dispositivo
Recupere ou verifique o endereço de gerenciamento

Padrão de coleta repetível
ssh admin@192.168.20.1 "show ip interface brief"

Verificação automatizada no Linux
ssh -o BatchMode=yes ops@192.168.20.1 hostname
```

O caminho de console funciona sem alcançabilidade IP e comprova o estado local do dispositivo. O Secure Shell então fornece coleta criptografada e repetível para chamados e scripts. O telnet nunca aparece porque o gerenciamento em texto claro é uma falha de conformidade. A verificação de hostname via script comprova que a autenticação não interativa funciona para coleta agendada de evidências. Cada caminho responde a uma pergunta diferente de alcançabilidade, e o chamado registra quais portas foram tentadas e em qual ordem.

| Método | Criptografia | Melhor momento | Ponto de atenção |
| --- | --- | --- | --- |
| Console | Apenas enlace físico | Recuperação com rede fora do ar | Exige presença ou servidor de terminal |
| SSH | Sim, porta 22 | Administração interativa e scripts | Verificar chaves de host |
| Telnet | Nenhuma, porta 23 | Apenas laboratórios legados | Credenciais legíveis no caminho |
| RDP | Sessões criptografadas, porta 3389 | Administração gráfica Windows | Disciplina de gateway e exposição |
| Túnel VPN | Criptografia do túnel | Acesso privado remoto | Escopo dividido versus completo |
| Consulta NMS | Depende da versão do protocolo | Evidência contínua | Credenciais e lacunas de cobertura |

### Escolha um caminho aprovado para gerenciar dispositivos

Primeiro identifique o dispositivo, as evidências solicitadas, a rede de gerenciamento aprovada e a pessoa que autorizou a alteração ou a coleta somente para leitura. O método de acesso deve corresponder aos recursos do dispositivo e ao caminho de controle da organização. O SSH protege a sessão de gerenciamento interativa durante o trânsito, mas, por si só, não comprova que o operador está no dispositivo correto ou tem a permissão necessária. Confirme o nome e o endereço do dispositivo com base no chamado ou inventário antes de executar comandos, e use a conta designada em vez de uma credencial compartilhada.

A VPN e o host de salto criam um caminho controlado da filial até o segmento de gerenciamento. Uma conexão direta de qualquer estação de trabalho pode contornar o monitoramento, os controles de acesso ou as restrições de origem. O Telnet não protege o conteúdo da sessão, então uma anotação antiga não é motivo válido para usá-lo. Se o SSH não estiver disponível, pare e siga o procedimento aprovado de exceção ou de console, em vez de trocar de protocolo sem avisar. Um console fora de banda pode ser adequado durante uma interrupção de rede quando o técnico tem autorização para usar esse caminho, mas o acesso deve ser registrado como uma rota separada.

Colete somente as evidências solicitadas. Comandos somente para leitura reduzem a possibilidade de uma alteração acidental de configuração, enquanto o NMS ou scripts aprovados podem ser melhores para inventários repetidos em muitos dispositivos. Armazene a saída no chamado ou local de evidências aprovado e evite copiar senhas, chaves privadas ou dados irrelevantes de clientes. Um registro de acesso útil inclui solicitante, aprovador, operador, dispositivo, método, caminho de origem, janela de tempo e evidências coletadas. Esse registro ajuda a diferenciar um problema real no dispositivo de uma falha no caminho de acesso e permite uma análise posterior sem expor credenciais.

:::predict É preciso verificar um switch gerenciado em uma filial, mas o caminho aprovado usa VPN e host de salto. O dispositivo oferece suporte a SSH, enquanto uma anotação antiga sugere Telnet a partir de qualquer estação de trabalho. Qual método de acesso o técnico deve usar?
Use a rota aprovada pela VPN e pelo host de salto. Em seguida, conecte-se por SSH a partir da estação de trabalho gerenciada, com a conta designada e a autorização de menor privilégio. Confirme a identidade do destino antes de coletar dados e registre o horário e o dispositivo. Não use o atalho Telnet não aprovado, que expõe a sessão e contorna a fronteira de gerenciamento prevista.
:::

```oca-lab
{
  "id": "ccst-net-approved-device-access",
  "type": "branch",
  "title": "Use o caminho de gerenciamento autorizado para obter evidências do dispositivo",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O switch da filial precisa ser verificado pela VPN e pelo host de salto aprovados. Há suporte a SSH, enquanto uma anotação antiga sugere Telnet a partir de qualquer estação de trabalho. Qual método o técnico deve escolher?",
      "choices": [
        {
          "label": "Use a estação de trabalho gerenciada pela VPN e pelo host de salto, confirme a identidade do dispositivo e conecte-se por SSH com a conta designada.",
          "verdict": "best",
          "outcome": "O operador segue a rota controlada e cria uma sessão de gerenciamento que pode ser atribuída a uma pessoa.",
          "explain": "O SSH protege a sessão durante o trânsito, enquanto a VPN e o host de salto impõem o caminho de gerenciamento esperado. Confirme o destino e use a conta designada com o menor privilégio necessário.",
          "next": "second"
        },
        {
          "label": "Conecte-se diretamente por Telnet a partir da estação de trabalho mais próxima para evitar a demora do host de salto.",
          "verdict": "avoid",
          "outcome": "A sessão contorna a fronteira de gerenciamento prevista e expõe seu conteúdo durante o trânsito.",
          "explain": "Uma anotação antiga não autoriza um atalho inseguro. Use a rota aprovada e um protocolo protegido compatível. Se o SSH não estiver disponível, pare e solicite uma exceção aprovada."
        }
      ]
    },
    "second": {
      "prompt": "O host de salto não consegue alcançar o switch no endereço indicado no chamado. O que o operador deve verificar antes de coletar ou alterar dados do dispositivo?",
      "choices": [
        {
          "label": "Experimente o endereço de fábrica e uma senha de administrador compartilhada em outro laptop.",
          "verdict": "avoid",
          "outcome": "A tentativa pode alcançar o dispositivo errado e usar uma credencial sem responsável identificável.",
          "explain": "Endereços não verificados e credenciais compartilhadas comprometem a confirmação do destino e a responsabilização pelo acesso. Mantenha a identidade e o caminho de gerenciamento aprovados."
        },
        {
          "label": "Confirme o endereço de destino e a identidade do dispositivo no inventário, depois verifique a rota aprovada e encaminhe a falha no caminho de acesso.",
          "verdict": "best",
          "outcome": "A equipe diferencia um problema de roteamento ou autorização de um problema no dispositivo sem contornar a fronteira.",
          "explain": "Primeiro confirme o destino pretendido e o caminho de gerenciamento. Registre a origem, o destino, o horário e o erro para a equipe responsável pela rede ou pelo acesso. Não use silenciosamente outro caminho."
        }
      ]
    }
  }
}
```

### Evidências na fronteira de acesso

Se a sessão SSH falhar, preserve a mensagem de erro exata e determine se a falha ocorre antes ou depois de o host de salto alcançar o segmento de gerenciamento. Uma expiração de tempo, uma rejeição de autenticação e um aviso sobre a chave do host indicam fronteiras diferentes. Confirme o endereço e o nome de destino no inventário, depois compare o caminho de origem permitido com o serviço de gerenciamento esperado pelo dispositivo. Não tente credenciais novamente em um destino incerto. Se a identidade da chave do host mudar inesperadamente, pare e peça ao responsável pelo dispositivo que valide a alteração por um canal confiável. Essa observação pode indicar uma substituição rotineira ou uma preocupação de segurança, e o técnico não deve presumir qual das duas é.

Uma conexão bem-sucedida também precisa ter escopo definido. O chamado deve explicar se o operador está coletando informações somente para leitura, aplicando uma alteração aprovada ou respondendo a uma interrupção. Limite os privilégios dos comandos à tarefa e registre a saída resultante em um local protegido. Quando um NMS já coleta o status solicitado, use o método de coleta aprovado em vez de abrir uma nova sessão interativa. Em uma sessão de console pontual, anote quem teve acesso físico ou remoto ao console e quando o acesso terminou. Esses detalhes tornam o método de acesso auditável sem expor credenciais nem ampliar permissões.

:::warning Armadilhas comuns
- Usar telnet em uma rede de produção alcançável por conveniência.
- Tratar cabos de console como entulho e descobrir sua falta durante uma queda.
- Expor RDP diretamente à internet sem um gateway.
- Executar scripts em frota com uma única senha compartilhada incorporada.
- Confundir escopo de túnel dividido com proteção de túnel completo.
:::

:::exam-lens Foco no exame
- O SSH criptografa e autentica o gerenciamento na porta 22.
- O telnet trafega em texto claro e pertence apenas a laboratórios.
- O console funciona fora de banda quando redes falham.
- VPNs estendem caminhos privados através de redes compartilhadas.
- NMS e scripts escalam a coleta de evidências com segurança.
:::

## Resumo

- Acesso de gerenciamento é um projeto de segurança, não um cardápio de conveniência.
- Jump hosts concentram e registram a administração.
- Controladores em nuvem trocam portas locais por registro de saída.
- A automação escala tanto o valor quanto o risco de credenciais.
- Nomeie o caminho e o escopo do túnel em cada registro.
