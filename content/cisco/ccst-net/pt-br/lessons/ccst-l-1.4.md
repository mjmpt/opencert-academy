---
id: ccst-l-1.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.4
lang: pt-br
title: Serviços em nuvem e locais
summary: Compare aplicações e serviços em nuvem e locais, incluindo nuvem pública, privada e híbrida, além de SaaS, PaaS e IaaS.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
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
Uma escola executa seu e-mail por meio de um provedor, mantém registros de alunos em um servidor em um armário e permite que professores trabalhem de casa por meio de uma VPN. Durante uma tempestade, a linha de banda larga cai. O e-mail continua chegando nos celulares via dados celulares, o servidor do armário funciona para a equipe dentro do prédio, mas professores em casa perdem o acesso aos registros. Um técnico que conhece apenas a palavra rede não consegue explicar a divisão. O modelo de implantação explica isso. A responsabilidade por hardware, sistemas operacionais, atualizações e backups muda entre a escola e os provedores dependendo de um serviço ser local (on-premises), software como serviço, plataforma como serviço ou infraestrutura como serviço.
:::

## O que você precisa saber

### Nuvem pública, privada e híbrida

Serviços de nuvem pública rodam em data centers do provedor e são compartilhados por muitos clientes através de uma rede. O provedor é dono dos prédios, da energia, do hardware e de grande parte da plataforma. O cliente aluga capacidade e configura locatários, identidades e aplicações. A nuvem privada é dedicada a uma única organização. Ela pode ficar no data center da organização ou em uma instalação hospedada, mas o uso é exclusivo. A nuvem híbrida mistura partes públicas e privadas sob um único desenho operacional, conectando-as para que dados e identidades se movam entre elas de forma planejada.

Local (on-premises) significa equipamentos localizados e operados pela própria organização. O servidor do armário da escola é local mesmo que sua licença de software tenha vindo de um fabricante. O controle é máximo e a responsabilidade também é máxima. A equipe precisa atualizar, fazer backup, proteger e substituir hardware. A nuvem pública transfere muitos deveres físicos para o provedor, mas o cliente ainda é dono da classificação de dados, credenciais de contas, regras de firewall e configuração de aplicações. Responsabilidade compartilhada é a frase de exame para memorizar: o provedor protege a nuvem em si, o cliente protege o que o cliente coloca na nuvem.

Trabalho híbrido é um padrão de trabalho, não um modelo de nuvem. A equipe divide o tempo entre escritório, casa e deslocamentos. Nuvem híbrida descreve mistura de infraestrutura. A redação do exame explora os nomes semelhantes. Uma questão sobre funcionários trabalhando de casa e do escritório em dias diferentes descreve trabalho híbrido. Uma questão sobre máquinas virtuais em um data center de provedor conectadas a um data center privado por meio de um enlace privado descreve nuvem híbrida.

### Linhas de responsabilidade de SaaS, PaaS e IaaS

Software como serviço, ou SaaS, entrega uma aplicação pronta pela rede, como e-mail hospedado ou um sistema de reservas. O provedor executa a aplicação, aplica atualizações nela e opera seu banco de dados. O cliente gerencia usuários, permissões e entrada de dados. Plataforma como serviço, ou PaaS, fornece um ambiente de execução gerenciado para código do cliente, como uma hospedagem de aplicação com serviços de banco de dados incluídos. O cliente escreve e implanta código e dados. O provedor atualiza o ambiente de execução, a camada de sistema operacional abaixo dele e a plataforma física.

Infraestrutura como serviço, ou IaaS, aluga hardware virtualizado: máquinas virtuais, redes e armazenamento. O cliente escolhe e atualiza o sistema operacional convidado e as aplicações. O provedor opera as instalações, os hipervisores e a rede física. A linha de responsabilidade desce conforme os serviços se tornam mais básicos. Para a solução de problemas, a linha indica qual console guarda as evidências. Falhas de SaaS geralmente ficam no status do provedor e nas configurações do locatário. Falhas de IaaS podem estar na máquina virtual do cliente, em seu grupo de segurança ou em sua tabela de rotas.

Exemplos fixam as camadas. Webmail em um navegador é SaaS. Um banco de dados gerenciado oferecido a desenvolvedores é PaaS. Um servidor virtual alugado onde a equipe instala o sistema operacional é IaaS. Um servidor físico alugado hospedado em um prédio do provedor, mas administrado integralmente pelo cliente, assemelha-se a IaaS em responsabilidade mesmo sem envolver hipervisor. Itens de exame associam o dever descrito à camada de serviço, em vez de se guiarem por nomes de marketing.

### Conectividade, identidade e comportamento em falhas

Aplicações locais falham com a energia do prédio, a rede local ou o próprio servidor. Um usuário da LAN alcança dispositivos vizinhos sem internet, desde que a comutação e o endereçamento continuem funcionando. SaaS entregue pela internet falha para um site quando o caminho de banda larga ou o DNS falha, embora usuários em celulares via dados celulares possam continuar trabalhando. IaaS e PaaS dependem dos planos de controle do provedor para provisionamento e frequentemente do caminho de dados através das redes do provedor. Páginas de status e verificações de integridade do locatário tornam-se parte das evidências de suporte para falhas em nuvem.

A identidade segue o serviço. Locatários SaaS autenticam no repositório de identidade do provedor. Projetos híbridos podem federar o login para que um único diretório atenda sistemas locais e em nuvem. Nuvens privadas frequentemente reutilizam o mesmo diretório corporativo. Senhas perdidas, registro multifator expirado e regras de acesso condicional podem parecer quedas de rede. Antes de refazer cabos, verifique logs de entrada e o status do serviço. A habilidade de suporte é controle de escopo: separe testes de alcançabilidade de rede de testes de identidade e saúde da aplicação.

Trabalho remoto e híbrido adiciona variedade de endpoints. Roteadores residenciais executam NAT. O Wi-Fi doméstico varia. VPN corporativa ou corretores de acesso zero trust medeiam caminhos para recursos privados. Perguntas de suporte devem capturar localização, tipo de conexão e se outros colegas no mesmo local veem a mesma falha. Uma falha que acompanha um único usuário em casa provavelmente tem escopo de endpoint ou rede doméstica. Uma falha que atinge todos os usuários do escritório aponta para LAN do site, WAN ou escopo de identidade compartilhada.

## Como funciona na prática

Registre o ambiente da escola com notas de alcançabilidade no estilo de atendimento telefônico. Cada linha indica onde o serviço roda e quem atualiza cada camada.

```
E-mail SaaS: o e-mail no navegador funciona com dados móveis e falha na escola durante interrupção da banda larga
Servidor de registros local: funciona no prédio; caminho de VPN de casa fica indisponível durante a interrupção
Servidor virtual alugado IaaS: console do provedor acessível; aplicação de patches no sistema convidado é da escola
Plataforma de aplicação gerenciada PaaS: provedor aplica patches no runtime; código é da escola
```

O comportamento dividido corresponde ao escopo de implantação. Celulares contornam a linha de banda larga da escola com falha e alcançam o provedor SaaS diretamente, portanto a continuidade do e-mail diz pouco sobre a LAN da escola. O servidor local de registros funciona internamente porque a comutação e o endereçamento da LAN sobrevivem a uma queda de internet. Professores em casa falham porque seu caminho atravessa a linha de banda larga da escola e a VPN. As evidências ficam claras quando cada teste nomeia o caminho: celular até SaaS, LAN até servidor local e internet residencial através da banda larga até a VPN.

| Modelo | Quem executa a aplicação | Quem atualiza o SO convidado | Exemplo típico |
| --- | --- | --- | --- |
| SaaS | Provedor | Provedor | E-mail hospedado |
| PaaS | Ambiente do provedor, código do cliente | Camada de plataforma do provedor | Hospedagem gerenciada de app |
| IaaS | Cliente em recursos alugados | Cliente | Servidor virtual alugado |
| Local (on-premises) | Cliente | Cliente | Servidor no armário |
| Nuvem híbrida | Mistura sob um desenho | Depende de cada parte | Servidor privado mais backup público |

### Análise guiada de chamado: relacione cada serviço à dependência que falhou

A tempestade não causou uma única falha uniforme na rede. O e-mail em um celular usando dados móveis depende do serviço hospedado pelo provedor e de uma rede de acesso alternativa. O servidor no armário continua disponível para a equipe dentro do prédio porque seu caminho local não depende da conexão de banda larga que falhou. Os professores em casa perdem o acesso porque o ponto de entrada da VPN ou o caminho de internet até ele depende da conexão que caiu. Classifique cada componente pelo local de implantação e pela responsabilidade: o provedor de e-mail opera o serviço hospedado, enquanto a escola continua responsável pelo servidor local e pelo processo de backup e atualização dele. Uma VPN fornece um caminho quando os pontos de extremidade e a conectividade estão disponíveis; ela não cria uma segunda conexão com a internet. Se a escola adotar uma plataforma hospedada para os registros, avalie identidade, acesso, tratamento de dados e responsabilidades do provedor, em vez de presumir que a mudança de local do servidor transfere todas as obrigações operacionais. Registre a dependência e o escopo exatos de cada interrupção e, se houver, teste um caminho de acesso alternativo aprovado. Esse diagnóstico explica por que o serviço local continuou disponível enquanto o acesso remoto falhou e ajuda a liderança a decidir se uma conexão redundante ou outro arranjo de serviço atende à necessidade real.

:::predict Durante uma interrupção da banda larga, o e-mail continua chegando aos celulares pela rede móvel, o servidor no armário funciona no local e os professores em casa perdem o acesso à VPN. Que dependência explica essa diferença?
Os serviços usam caminhos diferentes: o e-mail hospedado é acessado pela rede móvel, o servidor local permanece acessível na escola e a VPN depende do caminho de banda larga que falhou ou do ponto de extremidade correspondente. Mapeie separadamente as responsabilidades do provedor e da escola. Uma VPN não fornece uma conexão alternativa.
:::
```oca-lab
{
  "id": "ccst-14-school-service-boundaries",
  "type": "branch",
  "title": "Rastreie a interrupção na escola por serviço e caminho de acesso",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "A banda larga caiu. O e-mail hospedado ainda chega pela rede móvel, o servidor no armário funciona na escola e os professores em casa não conseguem acessar os registros pela VPN. O que deve ser mapeado primeiro?",
      "choices": [
        {
          "label": "Relacione cada serviço às dependências de conectividade do provedor, do ambiente local e do acesso remoto antes de propor uma mudança.",
          "verdict": "best",
          "outcome": "O incidente fica dividido em um caminho de serviço hospedado, um caminho de servidor local e um caminho de VPN remota.",
          "explain": "Os sintomas mostram que os serviços dependem de redes de acesso e responsabilidades de implantação diferentes. Classifique essas dependências antes de atribuir tudo a uma única interrupção geral.",
          "next": "response"
        },
        {
          "label": "Declare que a rede da escola está totalmente disponível porque o e-mail continua funcionando nos celulares.",
          "verdict": "avoid",
          "outcome": "O caminho do e-mail pela rede móvel não informa nada sobre a VPN doméstica ou o serviço local de banda larga que falharam.",
          "explain": "Um serviço funcionando em uma rede alternativa não comprova que os outros caminhos estão saudáveis. Registre o caminho usado por cada usuário e a dependência de cada serviço."
        }
      ]
    },
    "response": {
      "prompt": "A escola quer que os professores em casa continuem acessando os registros durante uma futura interrupção da banda larga. Qual proposta atende diretamente às evidências?",
      "choices": [
        {
          "label": "Mantenha a mesma única conexão de banda larga e confie na VPN para criar um segundo caminho de internet.",
          "verdict": "avoid",
          "outcome": "O acesso remoto continua dependendo da conexão que falhou, pois uma VPN é um túnel sobre uma rede disponível.",
          "explain": "Uma VPN não cria uma conexão alternativa. Para manter o acesso, é necessário um caminho de acesso disponível de forma independente e uma rota verificada até o serviço de registros."
        },
        {
          "label": "Avalie um caminho de conectividade independente e aprovado e teste o acesso à VPN por ele, documentando as responsabilidades da escola e do provedor.",
          "verdict": "best",
          "outcome": "A medida de continuidade proposta trata da dependência da banda larga que atualmente impede o acesso de casa.",
          "explain": "Uma VPN depende da conectividade com seu ponto de extremidade. É necessário avaliar e testar um caminho independente; mudar apenas os rótulos de implantação não fornece conectividade."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Presumir que o cliente atualiza servidores de aplicação SaaS porque o cliente possui uma conta de administrador.
- Confundir padrões de trabalho híbrido com infraestrutura de nuvem híbrida.
- Declarar a LAN fora do ar porque um site SaaS está inalcançável durante uma queda da banda larga.
- Esquecer falhas de identidade que imitam falhas de rede no login em nuvem.
- Culpar o provedor por um sistema operacional convidado desatualizado em IaaS.
:::

:::exam-lens Foco no exame
- Nuvem pública é locação compartilhada no provedor, nuvem privada é dedicada, híbrida mistura ambas.
- SaaS move o dever da aplicação para o provedor, PaaS move o dever do ambiente de execução, IaaS deixa deveres do sistema convidado com o cliente.
- Responsabilidade compartilhada separa segurança da plataforma de segurança dos dados e da configuração.
- Testes de caminho em nuvem devem nomear separadamente os escopos de banda larga, celular, VPN e LAN.
- Trabalho híbrido descreve pessoas, nuvem híbrida descreve infraestrutura.
:::

## Resumo

- Linhas de responsabilidade são o centro das comparações entre SaaS, PaaS e IaaS.
- Controle local traz deveres de atualização, backup e hardware.
- O escopo da falha segue a implantação: LAN, caminho de banda larga, provedor ou repositório de identidade.
- Páginas de status e logs de entrada são evidências de suporte de rede para serviços em nuvem.
