---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: pt-br
title: Escolha e configure o Azure Load Balancer para tráfego regional
summary: Associe o escopo e o SKU do Load Balancer à carga de trabalho e defina deliberadamente o frontend, o backend, a sonda, o balanceamento
  de carga e o comportamento de saída.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
Uma plataforma regional de venda de ingressos executa sua API em um Virtual Machine Scale Set. Uma implantação precisa manter o serviço acessível enquanto as instâncias são substituídas, e a equipe de operações precisa de um endereço de saída estável para a lista de permissões de um parceiro de pagamentos. O engenheiro de rede deve selecionar o escopo de balanceamento de carga adequado e definir a integridade, a distribuição de entrada e a tradução de saída como decisões separadas.
:::

## O que você precisa saber

### O limite do serviço

O Azure Load Balancer distribui fluxos TCP ou UDP na Camada 4. Ele não inspeciona caminhos HTTP, não encerra TLS nem toma decisões com base em um nome de host. Um cliente acessa um endereço IP e uma porta de frontend. Uma regra de balanceamento de carga mapeia essa combinação do frontend para um pool de backend e uma porta de backend. O serviço usa uma sonda de integridade para decidir quais membros do pool devem receber novos fluxos. O comportamento dos fluxos existentes e a persistência de conexão são separados do gerenciamento de sessão da aplicação. Portanto, um projeto que precisa de roteamento por caminho ou afinidade por cookie pertence a um proxy de aplicação, como o Application Gateway.

O caminho de dados tem quatro componentes: configuração de IP do frontend, pool de backend, sonda de integridade e regra. Uma regra sem um backend íntegro não pode atender ao tráfego. Um pool de backend sem uma regra não recebe fluxos de clientes por esse frontend. Registre explicitamente a porta de escuta e a porta de backend nas solicitações de alteração. Um frontend na porta TCP 443 pode mapear para uma porta de backend diferente se o serviço realmente estiver escutando nela, mas o próprio Load Balancer não descriptografa nem criptografa novamente o TLS.

### Escolhas de escopo e SKU

Use um Load Balancer regional quando as instâncias de backend estiverem em uma região do Azure e você precisar de um IP virtual de Camada 4 para essa região. Um Load Balancer entre regiões fornece um frontend global que distribui tráfego para Load Balancers regionais. Ele não substitui o plano de dados regional: cada região participante ainda precisa de uma implantação regional adequada e capacidade íntegra. A distribuição entre regiões é útil para resiliência regional ou entrada global na Camada 4. Ela não substitui a seleção de endpoint baseada em DNS quando os clientes precisam resolver para endpoints diferentes conforme uma política geográfica ou de desempenho.

Público e interno descrevem a acessibilidade do frontend. Um frontend público aceita tráfego de redes públicas, sujeito aos outros controles do projeto. Um frontend interno usa um endereço privado em uma rede virtual e atende chamadores com conectividade privada. Interno não significa que roteamento ou controles de acesso sejam desnecessários. A sub-rede, os emparelhamentos, as rotas e as regras de segurança de rede ainda determinam se um chamador consegue acessar o frontend.

O SKU Standard é a opção padrão adequada para novos projetos. Ele oferece o conjunto moderno de recursos e comportamento seguro por padrão. Os recursos de IP público e Load Balancer do SKU Basic foram desativados em 2025, portanto uma nova implantação não deve se basear no Basic. A seleção do SKU também afeta os recursos compatíveis, os tipos de backend, o comportamento de zona e a compatibilidade da configuração. Confirme as restrições regionais e do serviço atuais antes de alterar um frontend de produção, pois a migração de SKU pode exigir substituição em vez de uma simples alteração no local.

### Regras, sondas e comportamento dos fluxos

Uma regra de balanceamento de carga define o protocolo e a porta do frontend, a porta do backend, o pool de backend, a sonda e o comportamento de distribuição. A configuração de distribuição controla como novos fluxos são atribuídos. Um hash de cinco tuplas usa o IP de origem, a porta de origem, o IP de destino, a porta de destino e o protocolo. Um modo de afinidade por IP de origem usa menos campos e pode manter um cliente direcionado a um backend, mas pode distribuir de forma desigual quando muitos clientes compartilham um endereço de origem. Nenhum dos modos garante estado de sessão no nível da aplicação. Armazene o estado da sessão em um serviço compartilhado ou use um recurso da camada de aplicação quando ela precisar disso.

A sonda de integridade é um sinal de disponibilidade, não um teste sintético completo. Uma verificação TCP determina se é possível estabelecer uma conexão. Sondas HTTP ou HTTPS solicitam um caminho e avaliam a resposta. A aplicação deve expor um caminho que reflita a prontidão para esse tráfego. Se uma sonda apenas verificar se um processo aceita TCP, ela poderá marcar uma instância como íntegra mesmo quando as dependências estiverem indisponíveis. Por outro lado, uma verificação de dependências muito rigorosa pode remover todos os backends durante um incidente compartilhado em um serviço subsequente. Selecione o protocolo, a porta, o caminho, o intervalo e o limite de falhas da sonda de acordo com o comportamento de recuperação do serviço.

As regras de NAT de entrada são diferentes das regras de balanceamento de carga. Uma regra de NAT mapeia uma porta específica do frontend para uma instância e uma porta específicas do backend. Ela é útil para caminhos diretos de gerenciamento ou solução de problemas, embora o acesso de gerenciamento normalmente deva usar um serviço controlado, como o Bastion. Regras de NAT não distribuem solicitações por um pool. Evite atribuir o mesmo protocolo e porta de frontend a regras conflitantes.

A conectividade de saída também exige um projeto separado. Regras explícitas de saída definem como as instâncias de backend usam um frontend público para SNAT. Isso torna o endereço de origem e a capacidade de portas de saída mais previsíveis do que depender de comportamento implícito. Estime as conexões de saída simultâneas e a demanda por portas SNAT. Se a carga de trabalho precisar de conectividade de saída previsível em grande escala, compare o NAT Gateway com as regras de saída do Load Balancer em vez de presumir que uma regra de entrada também fornece tráfego de saída.

### Compare as decisões

| Requisito | Escolha do Load Balancer | Por que se encaixa |
| --- | --- | --- |
| Clientes privados precisam de um endpoint TCP regional | Frontend regional interno | O frontend pode ser acessado por roteamento privado |
| Clientes da Internet precisam de um endpoint TCP regional | Frontend regional público | O frontend pode ser acessado publicamente |
| Um ponto de entrada de Camada 4 abrange regiões | Load Balancer entre regiões | Os Load Balancers regionais continuam sendo os backends regionais |
| As solicitações dos clientes precisam de roteamento por URL ou host | Application Gateway | O Load Balancer não inspeciona dados da aplicação HTTP |
| Um backend precisa de um mapeamento fixo de porta de entrada | Regra de NAT de entrada | O NAT mapeia uma porta do frontend para uma instância específica |
| Os backends precisam de comportamento SNAT estável e explícito | Regra explícita de saída ou NAT Gateway | A saída é configurada separadamente da distribuição de entrada |

## Como funciona na prática

A plataforma de venda de ingressos tem duas instâncias de API em um conjunto de dimensionamento na região East US. A API escuta na porta TCP 8443, enquanto os clientes se conectam pela porta TCP 443. Um endpoint de prontidão retorna HTTP 200 somente depois que o processo carrega sua configuração e pode atender às solicitações. É necessário um frontend público Standard para o tráfego dos clientes, e o parceiro de pagamentos exige um endereço de origem de saída conhecido.

Primeiro, o operador cria um pool de backend a partir do conjunto de dimensionamento e, em seguida, cria a sonda na porta real de escuta da API e no caminho de prontidão. Uma regra conecta a porta TCP 443 do frontend à porta TCP 8443 do backend. Esse mapeamento explícito é útil: evita que um revisor suponha que a VM escuta na porta 443. No portal, a sequência equivalente é Load balancers, o recurso selecionado, Backend pools, Health probes e Load balancing rules. O frontend é criado em Frontend IP configuration. Os nomes devem identificar o ambiente e a finalidade, como `fe-public-prod` e `probe-api-ready`.

Uma configuração ilustrativa do Azure CLI para a regra é:

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

O comando pressupõe que o Load Balancer, o frontend, o pool e a sonda já existam. Antes de aplicá-lo, o engenheiro verifica se o frontend é Standard, se o pool contém o conjunto de dimensionamento pretendido e se o caminho da sonda pode ser acessado pelo Load Balancer. As regras de segurança de rede da sub-rede do backend devem permitir a sonda e os fluxos da aplicação. Uma regra pode ser sintaticamente válida e ainda assim não ter membros íntegros se a sonda estiver bloqueada ou se a aplicação retornar um status inesperado.

Para a saída do parceiro, o engenheiro documenta se o mesmo endereço público é adequado para SNAT e se a capacidade de portas atende à demanda de conexões. Se uma regra de saída for usada, o pool de backend deve ser o pool pretendido, e o endereço público do frontend deve ser o endereço aprovado pelo parceiro. Se for escolhido o NAT Gateway, sua associação será feita no nível da sub-rede, e a capacidade de endereços e as implicações de roteamento serão analisadas. O parceiro deve permitir o endereço realmente usado no caminho de saída, e não simplesmente o frontend de entrada dos clientes por suposição.

A implantação é feita em etapas. Primeiro, implante o endpoint de integridade e confirme sua resposta a partir de uma rede permitida. Em seguida, adicione um backend e verifique o estado da sonda. Depois, adicione a regra e teste tanto o listener público quanto a saída para o parceiro. Por fim, dimensione o pool e observe a integridade e a distribuição das conexões. Durante a reversão, remova ou desabilite a nova regra antes de alterar o frontend existente. Não exclua um IP público compartilhado que ainda seja usado por outro serviço.

:::predict A API de chamados recebe tráfego de clientes na porta TCP 443 da frente e escuta na porta TCP 8443 do backend. Depois que um novo probe foi adicionado, todos os membros do pool aparecem como não saudáveis. Que verificações isolam melhor a causa provável antes de alterar a regra de balanceamento?
Primeiro confira o protocolo do probe, a porta do backend, o caminho de prontidão, a resposta esperada e as regras de segurança de rede a partir da sub-rede do Load Balancer. O mapeamento de porta da frente para o backend pode estar correto enquanto um probe direcionado à porta ou ao caminho errado marca todas as instâncias como indisponíveis. Confirme se a aplicação devolve a resposta saudável documentada no caminho configurado e se o pool de backend contém o conjunto de escala pretendido. Em seguida, examine o estado do probe e sua associação à regra. Não deduza a prontidão do backend pelo estado de energia da VM e não altere o SNAT de saída para corrigir um resultado de saúde de entrada. Quando um membro ficar saudável, teste o listener de clientes e a saída para parceiros como caminhos separados, pois a distribuição de entrada e a tradução de origem de saída têm configurações distintas.
:::

:::warning Erros comuns
- Escolher o Load Balancer para roteamento por URL. Ele vê tuplas de transporte, então use um serviço que compreenda HTTP quando o roteamento depender do host ou do caminho.
- Tratar uma sonda como uma transação completa do usuário. A sonda deve indicar a prontidão do backend sem fazer com que uma interrupção em uma dependência externa remova todas as instâncias.
- Presumir que uma regra de entrada fornece acesso de saída às instâncias. Configure e verifique o SNAT separadamente.
- Usar afinidade por IP de origem como substituto para o estado de sessão compartilhado. NAT, proxies ou redes de operadoras podem concentrar muitos usuários atrás de um endereço.
- Selecionar um frontend entre regiões sem Load Balancers regionais e capacidade regional íntegra por trás dele.
- Reutilizar uma porta de frontend de produção em uma regra de NAT de entrada. Verifique a exclusividade do protocolo e da porta antes da implantação.
:::

:::exam-lens Foco no exame
- Associe a distribuição TCP ou UDP da Camada 4 ao escopo adequado do Load Balancer.
- Diferencie frontends públicos de internos e projetos regionais de projetos entre regiões.
- Identifique a função do pool de backend, da regra, do frontend e da sonda de integridade.
- Separe os requisitos de balanceamento de carga, NAT de entrada e SNAT de saída.
- Reconheça quando o roteamento que entende HTTP exige o Application Gateway.
:::

## Resumo

- O Load Balancer distribui fluxos TCP e UDP na Camada 4.
- O frontend, o pool de backend, a sonda e a regra devem ser compatíveis quanto às portas e aos protocolos.
- As opções público, interno, regional e entre regiões atendem a diferentes necessidades de acessibilidade e resiliência.
- As sondas determinam a elegibilidade dos backends. Elas devem medir uma prontidão útil sem depender excessivamente de outras dependências.
- O NAT de entrada mapeia uma porta para uma instância, enquanto o SNAT de saída exige seu próprio projeto.
- Standard é a escolha atual para novas implantações do Load Balancer.
