---
id: az700-l-delivery-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: pt-br
title: Criar listeners, pools, sondas e regras de roteamento do Application Gateway
summary: Conecte listeners voltados aos clientes às configurações HTTP e a pools de back-end íntegros por meio de regras básicas ou baseadas em
  caminhos, com planejamento deliberado de dimensionamento e sondas.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
  title: How an application gateway works (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - application gateway accepts incoming traffic on one or more listeners
  - request routing rule that's associated with the listener
  - route requests to different backend pools based on the URL path
  - health of the server is determined by a health probe
- url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
  title: Health monitoring overview for Azure Application Gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - monitors the health of all the servers
  - automatically stops sending traffic to any server
  - default probe uses the port number
  - Custom Probes to configure them your way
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
Um portal regional de seguros está migrando o site de clientes e a API de sinistros para trás de um único Application Gateway. O hostname público deve servir o site, `/claims/*` deve direcionar para um pool de API separado, e instâncias não íntegras devem parar de receber novas solicitações. Uma análise de capacidade também pergunta se o dimensionamento deve usar um número fixo de instâncias definido manualmente ou se o gateway deve usar o dimensionamento automático conforme o volume de sinistros mudar.
:::

## O que você precisa saber

### O Application Gateway é um ponto de entrada com reconhecimento de HTTP

O Application Gateway opera na camada de aplicação para tráfego HTTP e HTTPS. Ele aceita uma conexão de cliente em um IP de front-end e listener, avalia a regra de roteamento da solicitação e encaminha a solicitação para um pool de back-end usando configurações de back-end. Ele pode selecionar um pool apenas com base no listener ou, no roteamento baseado em caminhos, com base no caminho da URL da solicitação. Diferentemente do Azure Load Balancer, o gateway entende as informações de host e caminho HTTP. Ele é regional, portanto, uma arquitetura global com várias regiões precisa de uma camada adicional de roteamento global.

O caminho da solicitação pode ser descrito assim: cliente, IP de front-end, listener, regra de roteamento, pool de back-end, configuração de back-end e servidor de back-end. As sondas de integridade determinam quais servidores estão aptos a receber tráfego. Uma incompatibilidade em qualquer etapa pode aparecer como um erro genérico do gateway. Por exemplo, um listener pode aceitar o hostname esperado enquanto a configuração de back-end envia um cabeçalho de host diferente, fazendo com que o aplicativo rejeite a solicitação. Diagnostique cada etapa em vez de alterar o pool de back-end sem verificar a causa.

### Listeners e regras

Um listener associa o IP de front-end, a porta, o protocolo e, para listeners baseados em host, um hostname. Um listener básico aceita tráfego sem corresponder a um nome de host específico. Um listener multisite oferece suporte a sites baseados em host que compartilham endereços e portas de front-end. Listeners HTTPS também associam um certificado para encerramento de TLS. Verifique se o DNS resolve o hostname pretendido para o front-end do gateway e se os nomes no certificado incluem o host apresentado pelos clientes.

Uma regra de roteamento básica envia todas as solicitações associadas ao listener para um pool de back-end. Uma regra baseada em caminhos mapeia padrões de caminho da URL para pools diferentes, como `/claims/*` para uma API e `/` para uma camada web. A correspondência de caminhos usa o caminho da URL, não os parâmetros de consulta. O planejamento da prioridade das regras e da correspondência dos listeners deve evitar que um listener ou caminho abrangente capture tráfego destinado a uma rota mais específica. Redirecionamentos e reescritas são ações separadas, com configurações próprias.

### Pools, configurações e sondas de back-end

Os pools de back-end identificam destinos como máquinas virtuais, conjuntos de dimensionamento ou endpoints de serviço compatíveis. As configurações de back-end descrevem como o Application Gateway se conecta a esses destinos, incluindo protocolo, porta, comportamento de afinidade baseada em cookies, drenagem de conexões, tempo limite da solicitação e comportamento do nome do host. Um back-end pode estar íntegro no nível de transporte enquanto o aplicativo retorna um erro. Por isso, use uma sonda personalizada quando a verificação padrão não representar a prontidão do serviço.

A sonda padrão usa a porta e o comportamento predefinido associados às configurações de back-end. Uma sonda personalizada permite especificar protocolo, caminho, host, intervalo, tempo limite, limite de instâncias não íntegras e faixa de status aceita. O caminho deve retornar uma resposta que indique que o servidor está pronto para a carga de trabalho roteada. Se o aplicativo hospedar vários sites, configure o host da sonda para que o site pretendido responda. O Application Gateway deixa de enviar tráfego para um servidor que considera não íntegro e retoma o envio quando as sondas voltam a considerá-lo íntegro.

### Opções de capacidade

A capacidade manual usa uma quantidade de instâncias definida. Ela oferece uma infraestrutura planejada fixa, mas a equipe precisa estimar a demanda de pico e dimensionar antes que o tráfego aumente. O dimensionamento automático ajusta a capacidade das instâncias dentro de valores mínimo e máximo configurados. Ele reduz a necessidade de prever cada pico de tráfego, mas a sub-rede ainda precisa ter endereços suficientes e o dimensionamento leva tempo. O suporte a zonas, a disponibilidade regional, o SKU do gateway e as configurações de capacidade devem ser verificados em conjunto. O dimensionamento automático não elimina a necessidade de planejar a capacidade nem de dimensionar os back-ends.

| Opção de design | Útil quando | Consideração operacional |
| --- | --- | --- |
| Listener e regra básicos | Há um site e um comportamento de back-end | Todas as solicitações usam o pool e as configurações associados |
| Listener multisite | Vários hostnames compartilham um front-end | A correspondência de host e os nomes no certificado precisam estar alinhados |
| Roteamento baseado em caminhos | Um hostname atende a várias camadas de aplicativo | Os padrões não devem se sobrepor de forma inesperada |
| Sonda padrão | O back-end usa a resposta padrão esperada | Pode não representar a prontidão do aplicativo |
| Sonda personalizada | É necessário controlar o host, o caminho ou o comportamento da resposta | As regras de rede precisam permitir o tráfego das sondas |
| Capacidade manual | A demanda é estável e deve permanecer deliberadamente fixa | Os operadores são responsáveis por alterar o dimensionamento e manter a folga |
| Dimensionamento automático | A demanda varia e é necessária elasticidade com limites definidos | O espaço da sub-rede e os limites de escala continuam restringindo o crescimento |

## Como funciona na prática

O portal usa `portal.fabrikam.example` para o site de clientes e `api.fabrikam.example` para sinistros. Ambos resolvem para um front-end público, mas a equipe escolhe listeners baseados em host porque os certificados e o comportamento das solicitações são diferentes. O listener do portal roteia `/claims/*` para `pool-claims`; os outros caminhos do portal seguem para `pool-web`. O hostname da API usa um listener separado e uma regra básica para `pool-claims`.

O serviço de sinistros atende em HTTPS 443 e exige o nome de host original. A configuração de back-end usa HTTPS e define o comportamento correto do host. A equipe instala a cadeia de certificados esperada pelo back-end e verifica se o gateway consegue resolver os destinos do pool. Uma sonda personalizada solicita `/ready` usando o hostname de sinistros. Ela aceita apenas a faixa de respostas saudáveis documentada para o serviço, e as regras da sub-rede de back-end permitem tráfego da sub-rede do Application Gateway.

O modelo de configuração é assim:

```text
frontend:      IP público, TCP 443
listener:      HTTPS, host api.fabrikam.example, certificado api-cert
regra:         basic, listener api-listener
pool de backend: pool-claims, instâncias do serviço claims
backend:       HTTPS 443, host api.fabrikam.example
probe:         HTTPS /ready, host api.fabrikam.example
```

Este é um diagrama para revisão, não uma transcrição de CLI pronta para implantação. Antes de alterar o gateway em produção, o engenheiro confirma o hostname do listener, a porta de front-end, a associação do certificado, o protocolo do back-end, o host da sonda e os membros do pool no portal ou no modelo de implantação. Ele testa a partir de um cliente externo e verifica a integridade do back-end na exibição de monitoramento do gateway. Uma falha no handshake TLS indica um possível problema na configuração do certificado do listener ou do protocolo. Um listener íntegro com todos os back-ends não íntegros pode indicar problemas no caminho, host ou porta da sonda, no certificado, na resolução de nomes ou no acesso à rede.

A camada web tem uma demanda previsível nos dias úteis, enquanto o tráfego de sinistros atinge picos acentuados após eventos climáticos importantes. A equipe seleciona o dimensionamento automático com valores mínimo e máximo revisados, em vez de atribuir uma quantidade fixa com base na média. Ela reserva capacidade de sub-rede para a infraestrutura máxima do gateway e verifica se o back-end consegue escalar em uma taxa compatível. Um teste de carga valida a rota completa e registra a latência, a quantidade de back-ends íntegros e o comportamento do dimensionamento.

Para a implantação, a equipe adiciona um novo listener e uma nova regra em paralelo à rota existente. Depois que o novo hostname passa nas verificações de certificado e integridade, o DNS é alterado durante a janela aprovada. A reversão retorna o DNS ao endpoint existente e remove a nova regra somente após a análise das conexões e dos logs. A equipe evita alterar configurações de back-end compartilhadas pelas regras antigas e novas durante a transição, pois isso poderia alterar os dois caminhos.

:::predict Um novo listener `api.fabrikam.example` tem certificado válido e aceita HTTPS externo, mas o backend de claims aparece como não saudável enquanto sua VM está ligada. Que configurações o engenheiro deve comparar antes de ampliar o gateway?
Compare o protocolo, a porta, o nome do host, o caminho e a resposta esperada nas configurações de backend e no probe personalizado. Depois confirme a resolução de nomes e o acesso de rede a partir da sub-rede do Application Gateway. O backend escuta em HTTPS 443 e exige o nome de host da API, então um probe com host padrão ou caminho raiz não relacionado pode falhar mesmo com o processo em execução. Confira o certificado do backend e a resposta do serviço em `/ready`, além das regras da sub-rede que permitem tráfego do probe. Ampliar a capacidade do gateway não corrige host, certificado ou teste de prontidão incompatível. Depois de corrigir a incompatibilidade específica, verifique a saúde do backend e uma solicitação real pelo listener antes de ajustar os limites de capacidade.
:::

:::warning Armadilhas comuns
- Usar o Load Balancer quando o requisito depende do host HTTP ou do caminho da URL.
- Criar um listener sem verificar se o DNS e o hostname do certificado correspondem.
- Presumir que um membro do pool de back-end está íntegro porque a VM está em execução.
- Verificar a página raiz quando o back-end exige um cabeçalho de host ou um caminho de prontidão.
- Permitir que um padrão de caminho abrangente sobreponha uma rota de aplicativo mais específica.
- Habilitar o dimensionamento automático sem espaço suficiente para endereços na sub-rede ou capacidade de back-end.
:::

:::exam-lens Foco no exame
- Rastrear a relação entre front-end, listener, regra de roteamento, configurações de back-end, pool e sonda.
- Escolher entre listeners básicos e multisite e entre roteamento básico e baseado em caminhos.
- Diagnosticar back-ends não íntegros verificando protocolo, host, porta e caminho da sonda, além do acesso à rede.
- Comparar a quantidade manual de instâncias com o dimensionamento automático, considerando os limites de capacidade e da sub-rede.
- Distinguir as responsabilidades regionais do Application Gateway da seleção global de tráfego.
:::

## Resumo

- O Application Gateway roteia solicitações HTTP e HTTPS usando listeners e regras de roteamento.
- Um listener corresponde ao tráfego de front-end, enquanto uma regra seleciona o comportamento do back-end.
- Regras baseadas em caminhos selecionam pools pelo caminho da URL, não pela string de consulta.
- As configurações de back-end e as sondas precisam refletir como o aplicativo realmente responde.
- Tanto as opções manuais quanto as automáticas exigem folga e planejamento da sub-rede.
- Solucione problemas na cadeia de solicitação, um componente por vez.
