---
id: az700-l-core-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: pt-br
title: Diagnosticar e monitorar a integridade da rede do Azure
summary: Escolha os diagnósticos do Network Watcher, o Connection Monitor e os insights de rede com base no escopo e na duração do problema de
  rede.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-watcher-overview
  title: Azure Network Watcher overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides a suite of tools to monitor, diagnose, view metrics
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-insights-overview
  title: Azure Monitor Network Insights (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - It also provides access to network monitoring capabilities like Connection monitor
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
A equipe de uma plataforma de varejo recebe relatos de que as VMs de checkout em uma região falham intermitentemente ao tentar alcançar um endpoint de pagamento. O suporte técnico tem capturas de tela de um indicador verde de integridade da VM, mas não tem evidências sobre perda de pacotes, seleção de rota ou componente de rede responsável. A liderança de operações solicita um diagnóstico repetível e uma visualização de monitoramento que possa detectar o próximo incidente.
:::

## O que você precisa saber

### Diferencie diagnósticos pontuais de monitoramento contínuo

O Azure Network Watcher oferece recursos de diagnóstico e monitoramento de rede para recursos de rede virtual do Azure. Suas ferramentas respondem a perguntas específicas sobre um fluxo ou uma interface. O Azure Monitor coleta e apresenta telemetria operacional, enquanto os insights de rede mostram a integridade dos recursos, a conectividade e o contexto do tráfego no portal do Azure. O exame espera que você selecione a ferramenta adequada ao sintoma, em vez de tratar todas as áreas de monitoramento como intercambiáveis.

O IP flow verify avalia uma decisão de NSG para uma interface e uma tupla de pacote especificadas, incluindo origem, destino, protocolo e portas. Ele pode identificar a regra que produziu a decisão. Não pode provar que o aplicativo de destino está escutando ou que um dispositivo de firewall permite o fluxo. O diagnóstico Next hop resolve o destino da rota que o Azure usará para um destino a partir de uma interface de VM. Use-o para distinguir um caminho para a Internet, um gateway, um NVA ou um destino inacessível.

O Connection troubleshoot testa a conectividade de uma VM do Azure até um destino. Ele pode ajudar a identificar uma falha de conectividade ao longo do caminho testado. O Connection Monitor fornece monitoramento contínuo entre endpoints configurados e informa medidas como perda de pacotes e latência. É a melhor opção quando o requisito é observar uma conexão ao longo do tempo e detectar degradação, em vez de executar um único diagnóstico no momento da abertura de um chamado.

O Packet capture registra o tráfego de rede para uma análise mais aprofundada dos protocolos quando diagnósticos mais simples não explicam uma falha. Ele pode gerar dados confidenciais, portanto, limite o escopo, a duração e o acesso às capturas de acordo com o procedimento de incidentes da organização. Um flow log fornece metadados sobre fluxos de rede para análise posterior e identificação de tendências. Não é uma captura de pacotes e não contém cargas úteis de aplicativos.

### Use os insights de rede para obter contexto dos recursos

Os insights de rede reúnem visualizações de recursos de rede e informações sobre conectividade ou tráfego. Uma visualização de topologia pode ajudar um operador a entender as relações entre recursos e regiões. Essa visualização é um auxílio operacional, não substitui a verificação de rotas efetivas ou políticas de segurança. Se uma visualização sugerir um caminho, confirme a rota e a política nos recursos que realmente encaminham ou filtram os pacotes.

A integridade da rede, as métricas de recursos, os resultados de diagnóstico e os logs abrangem períodos diferentes. Um sinal de integridade pode informar uma condição da plataforma ou do recurso. Uma métrica pode mostrar uma mudança na taxa de transferência ou no comportamento da conexão. Uma ferramenta de diagnóstico testa um fluxo especificado. Um log registra eventos ou metadados de fluxo ao longo do tempo. Correlacione os carimbos de data e hora e os identificadores de recursos antes de tirar conclusões com base em várias visualizações.

O Azure Monitor for Networks e o Network Watcher se complementam. O Network Watcher oferece diagnósticos de rede direcionados e monitoramento de conexão. O Azure Monitor oferece análises e alertas mais amplos de métricas e logs. Os insights de rede podem oferecer visualizações no nível dos recursos. Escolha o sinal mais direto para o incidente e, em seguida, use o monitoramento centralizado para detectar recorrências e alertar a equipe responsável.

### Crie uma sequência de diagnóstico útil

Comece com uma tupla de cinco elementos precisa, quando aplicável: endereço de origem, porta de origem, endereço de destino, porta de destino e protocolo. Determine se a resolução de nomes está envolvida testando o endereço de destino resolvido. Verifique a rota efetiva da interface de origem. Se a rota estiver correta, teste as regras de segurança. Se o pacote for permitido e roteado, inspecione os logs do firewall ou do NVA e, em seguida, o listener de destino. Teste também o caminho de retorno.

Um resultado de diagnóstico é tão bom quanto as entradas fornecidas. O IP flow verify pode informar uma decisão de NSG somente para a interface e a direção de fluxo especificadas. Um teste para um endereço IP não testa o DNS. Um endpoint do Connection Monitor que usa um nome de host pode incorporar a resolução de nomes, dependendo da configuração e do comportamento do agente. Registre se o destino era um endereço IP ou um nome de domínio totalmente qualificado para que comparações futuras sejam válidas.

## Como funciona na prática

A VM de checkout em 10.70.2.8 se conecta a uma API de pagamento em 198.51.100.40 pela porta TCP 443. Primeiro, o operador confirma que o aplicativo resolveu o endereço esperado do endpoint. No Network Watcher, o engenheiro executa o IP flow verify na NIC da VM com direção de saída, protocolo TCP, endereço local 10.70.2.8, porta local 51000, endereço remoto 198.51.100.40 e porta remota 443. Se a ferramenta identificar uma negação do NSG, a equipe revisa a regra indicada e sua prioridade antes de alterar a política.

Em seguida, o operador usa o Next hop para 198.51.100.40. Se o resultado indicar um dispositivo virtual, a equipe verifica a rota e os logs do NVA. Se indicar Internet, a equipe verifica o design de saída esperado e a política de saída. Se o próximo salto for inesperado, inspecione a tabela de rotas da sub-rede e as rotas efetivas antes de alterar o NSG. Uma regra de segurança não corrige uma rota incorreta.

Para observação contínua, a equipe cria um teste do Connection Monitor das VMs de aplicativo representativas até o endpoint de pagamento. Ele acompanha a acessibilidade e o desempenho ao longo do tempo. A equipe escolhe a frequência do teste e o limite de alerta com base no objetivo de serviço e, em seguida, encaminha os alertas para o grupo de plantão. Um teste pontual bem-sucedido e de curta duração não deve encerrar um incidente quando a falha relatada é intermitente.

Um registro de incidente útil inclui a origem do teste, o destino, o protocolo, a porta, o intervalo de tempo, o resultado da rota, o resultado do NSG, o gráfico de monitoramento e qualquer referência a logs do NVA. Essas evidências permitem que outro engenheiro reproduza o diagnóstico. Também ajudam a distinguir uma falha no caminho de rede de uma indisponibilidade do serviço de pagamento ou de uma alteração de DNS.

| Ferramenta ou visualização | Pergunta principal | Evidências típicas |
| --- | --- | --- |
| IP flow verify | Uma regra de NSG permitiu ou negou este fluxo? | Decisão e regra correspondente |
| Next hop | Para onde o Azure encaminha este destino? | Tipo e endereço do próximo salto selecionado |
| Connection troubleshoot | Esta origem consegue alcançar o destino especificado agora? | Avaliação da conectividade e indícios do problema |
| Connection Monitor | A conectividade permanece íntegra ao longo do tempo? | Acessibilidade, latência, perda de pacotes e visualização do caminho |
| Network insights | Que contexto dos recursos e da topologia ajuda a explicar o problema? | Visualização de recursos, topologia e pontos de entrada para diagnósticos |
| Packet capture | Que pacotes estão presentes na interface selecionada? | Captura no nível de protocolo para análise delimitada |

:::predict A VM de checkout apresenta falhas intermitentes de TCP 443, o IP flow verify permite a tupla de saída especificada e Next hop seleciona o dispositivo virtual esperado. Que evidências a equipe deve coletar em seguida para distinguir um problema transitório de caminho de uma indisponibilidade da aplicação?
Execute o Connection Monitor em VMs de checkout representativas até o endpoint de pagamento durante um período de observação útil e correlacione os resultados de conectividade, latência e perda de pacotes com os logs do dispositivo e os horários da aplicação. A decisão de NSG que permite o tráfego e a rota esperada reduzem as possibilidades, mas não provam que o dispositivo encaminhou o fluxo nem que o listener de pagamento respondeu. Um único resultado bem-sucedido de Connection troubleshoot também não descarta perda intermitente. Mantenha consistentes o endpoint e o protocolo do teste, registre se ele usa um nome de host ou endereço e compare o mesmo intervalo nos dados de monitoramento e serviço. Se o monitoramento mostrar um caminho estável enquanto os erros da aplicação continuam, a pessoa responsável pela aplicação pode investigar a saúde do listener ou das dependências. Se a degradação coincidir com eventos do dispositivo, a equipe de rede terá um problema de caminho bem delimitado para investigar.
:::

:::warning Armadilhas comuns
- Usar o IP flow verify para comprovar a integridade do aplicativo de ponta a ponta. Ele informa uma decisão de regra de segurança, não o estado do listener.
- Executar o Next hop quando o problema é uma negação do NSG. Ele informa o roteamento, não avalia as regras.
- Usar um único teste do Connection troubleshoot para um problema intermitente. Configure o monitoramento contínuo para observações repetidas.
- Tratar uma visualização de topologia como prova da rota selecionada. Confirme as rotas efetivas na interface de origem.
- Confundir flow logs com captura de pacotes. Os registros de fluxo são metadados e não mostram as cargas úteis dos aplicativos.
- Comparar dados de monitoramento de períodos ou destinos diferentes. Alinhe o endpoint, o protocolo e o carimbo de data e hora antes de correlacionar os dados.
:::

:::exam-lens Foco no exame
- Associe o IP flow verify a perguntas sobre permissão ou negação por NSG.
- Associe o Next hop a perguntas sobre seleção de rota.
- Diferencie os testes pontuais do Connection troubleshoot dos testes contínuos do Connection Monitor.
- Use os insights de rede para obter contexto da topologia e dos recursos e, em seguida, verifique diretamente a rota e a política.
- Selecione o Packet capture quando precisar de evidências no nível de protocolo e controle o escopo da captura.
:::

## Resumo

- As ferramentas do Network Watcher inspecionam questões específicas de conectividade e roteamento.
- O Connection Monitor foi projetado para o monitoramento contínuo de endpoints.
- Os insights de rede fornecem contexto de recursos e topologia para os operadores.
- Métricas, flow logs, diagnósticos e capturas de pacotes representam tipos diferentes de evidência.
- Uma investigação reproduzível registra endpoints, protocolo, horário, rota e resultados de segurança.
