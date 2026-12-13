---
id: az700-l-connectivity-1b
exam: az-700
lang: pt-br
title: Solucionar problemas de rotas e políticas de VPN site a site
summary: Isole problemas de negociação de túneis site a site, políticas de IPsec,
  roteamento, caminho de retorno e design do Azure Extended Network.
---

## Cenário

Um fabricante tem um túnel VPN do Azure estável, mas os usuários relatam que uma sub-rede não consegue acessar um novo aplicativo no datacenter. Uma captura de pacotes mostra o tráfego entrando no túnel sem receber resposta. A equipe de rede também planeja substituir o firewall e precisa preservar o serviço durante a mudança. Você é responsável por isolar a falha por camada, confirmar a política de IPsec e tornar mensurável o plano de failover.

## O que você precisa saber

### Verifique o túnel como uma sequência de estados

Uma conexão VPN tem várias condições independentes. O gateway precisa estar provisionado, o endpoint do peer precisa estar acessível, a negociação IKE precisa ser concluída, as associações de segurança do IPsec precisam ser instaladas e o tráfego precisa corresponder aos seletores ou às rotas negociados. O status do plano de controle, por si só, não prova que o caminho da carga de trabalho está saudável. Registre o status e o horário de cada teste para distinguir uma falha de negociação transitória de um defeito persistente de rota.

Comece pelo status da conexão do Azure e pelos eventos de diagnóstico. Verifique o estado correspondente de IKE e das associações de segurança do IPsec no dispositivo do cliente. Se o lado do Azure informar que está desconectado, compare os endereços dos peers, as chaves compartilhadas, a versão do IKE, as propostas e as datas de rotação da chave pré-compartilhada. Se informar que está conectado, verifique as rotas e os contadores de pacotes antes de alterar a criptografia. Confirme se o endereço público do dispositivo do cliente não mudou e se os firewalls intermediários permitem o tráfego IPsec necessário.

Para as verificações do plano de dados, teste um destino conhecido a partir de uma origem conhecida e registre o endereço de origem, o endereço de destino, o protocolo e o horário. Inspecione as rotas efetivas da VM para confirmar que o prefixo do datacenter seleciona o gateway de rede virtual. Inspecione a tabela de rotas do dispositivo remoto para confirmar que o prefixo do Azure seleciona a VPN. Em seguida, inspecione NSGs, o Azure Firewall, as regras do firewall do cliente e o firewall do host de destino. O tráfego de retorno precisa seguir uma rota válida. O roteamento assimétrico pode interromper a inspeção com estado mesmo quando o caminho de ida está correto.

### Combine os parâmetros de IPsec e IKE

O Internet Key Exchange (IKE) negocia a associação segura usada pelo IPsec. Ambos os peers precisam de configurações compatíveis para a versão do IKE, os algoritmos de criptografia e integridade, o grupo Diffie-Hellman e os valores de duração. Os valores exatos compatíveis dependem do SKU e da configuração do gateway. Use a tabela atual de políticas compatíveis do Azure e as instruções do fornecedor do dispositivo do cliente. Não copie uma política criptográfica de um túnel sem relação e suponha que ela seja compatível.

Uma política personalizada de IPsec/IKE é útil quando um parceiro exige um conjunto definido de algoritmos ou temporizadores. Ela precisa ser aplicada de forma consistente à conexão do Azure e ao dispositivo do cliente. Uma incompatibilidade pode impedir totalmente a negociação. Se uma política personalizada não for necessária, a política padrão reduz o desvio de configuração. Quando uma política mudar, coordene os dois lados e capture uma configuração de reversão antes de aplicá-la.

Os seletores de tráfego baseados em política são outra fonte de confusão. Os seletores definem os intervalos de endereços locais e remotos protegidos pelo túnel. Um gateway baseado em rotas geralmente deriva o tratamento do tráfego a partir das rotas, enquanto um design baseado em política usa pares explícitos de seletores. Se apenas um subconjunto dos prefixos falhar, compare os seletores e as rotas anunciadas ou configuradas com o plano de endereçamento real. Se todo o tráfego falhar durante a negociação, investigue primeiro o IKE e a acessibilidade do peer.

### Solucione problemas de rotas e prefixos

Um prefixo desatualizado no gateway de rede local pode direcionar incorretamente o tráfego do Azure. Compare-o com a tabela de roteamento do cliente e a lista de prefixos do site aprovada formalmente. Verifique se há sobreposição com os intervalos da VNet do Azure, redes emparelhadas e outros sites VPN. Na VM do Azure, inspecione as rotas efetivas em vez de consultar apenas o recurso da tabela de rotas da sub-rede. Uma rota mais específica ou uma rota aprendida por BGP pode ter precedência sobre uma rota ampla esperada.

Se o BGP for usado, inspecione o estado do peer, os prefixos anunciados e as rotas selecionadas nos dois lados. O fato de o BGP estar estabelecido não garante que as redes corretas estejam sendo anunciadas. Verifique se um dispositivo do cliente filtra os prefixos do Azure ou se uma rota é retirada durante o failover. Se o BGP não for usado, atualize o gateway de rede local e as rotas do cliente seguindo o controle de mudanças. Valide as duas direções após cada mudança.

### Planeje o Azure Extended Network como uma extensão definida

Azure Extended Network é uma subcompetência do objetivo no guia de estudo, mas é uma solução distinta, com pré-requisitos e padrões de implantação compatíveis. Não a trate como um recurso genérico de toda conexão VPN nem a use para justificar espaço de endereçamento sobreposto não planejado. Consulte a documentação atual do Azure Extended Network para conhecer os cenários, componentes e limites operacionais compatíveis antes de propô-lo. Declare o requisito real que ele atende, como estender um design de rede existente, e depois valide se há suporte para a topologia e o plano de mudanças da organização.

Documente os limites de responsabilidade. O gateway de VPN do Azure e o endpoint de VPN do cliente ainda exigem monitoramento independente. O design do Microsoft Learn descreve a extensão de uma sub-rede local para o Azure, para que máquinas virtuais selecionadas possam manter seus endereços privados originais durante a migração. Ele usa um par de appliances virtuais do Windows Server, um local e outro no Azure, conectados por um túnel VXLAN bidirecional. Cada sub-rede estendida precisa do próprio par de appliances. A Microsoft documenta um limite de até 250 endereços IP e cerca de 700 Mbps de taxa de transferência agregada, com a taxa real variando conforme a CPU do appliance. A mesma página do Learn informa que a extensão do Windows Admin Center não está disponível atualmente no feed de extensões na versão 2410. Verifique a disponibilidade atual da extensão antes de planejar uma implantação e trate a solução como uma ponte de migração com restrições, não como um design de rede geral. Verifique como as rotas, a resolução de nomes e a recuperação de falhas se comportam na arquitetura selecionada. Crie um teste para a manutenção planejada e para a perda do endpoint remoto. Um rótulo de design não substitui um diagrama de caminho testado.

## Como funciona na prática

Uma sub-rede de armazém `10.51.12.0/24` não consegue acessar o serviço do datacenter `10.20.44.18`. O status da VPN é conectado. O engenheiro primeiro captura a rota efetiva da VM para `10.20.44.18`; ela aponta para o gateway de rede virtual. O administrador remoto confirma que `10.51.0.0/16` está ausente da tabela de rotas do datacenter. A correção é anunciar ou adicionar o prefixo do Azure no dispositivo do cliente e, em seguida, verificar o caminho de retorno. Não é necessário alterar a política de IKE.

Em um segundo problema intermitente, ambos os peers mostram falhas repetidas de negociação IKE após uma mudança no firewall. O registro de mudança mostra que o endpoint público remoto foi atualizado, mas o gateway de rede local ainda contém o endereço antigo. Atualize esse endpoint por meio de uma mudança aprovada, confirme a acessibilidade e compare os valores da política de IKE em cada lado. Capture o status da conexão e os testes do plano de dados após o sucesso da negociação.

Um registro de teste prático pode ser mantido como texto estruturado durante uma janela de manutenção:

```text
Test: warehouse-to-inventory
Source: 10.51.12.25
Destination: 10.20.44.18:443
Azure effective route: Virtual network gateway
Customer route to 10.51.0.0/16: VPN interface
IKE/IPsec state: established
Application result: TCP handshake succeeds
Return path: symmetric through VPN
```

Esse registro transforma “a VPN está ativa” em uma afirmação que pode ser testada. Se o serviço falhar mais tarde, compare a rota efetiva, o estado do peer e os contadores de pacotes com essa linha de base. Evite incluir segredos ou cargas completas de pacotes no chamado. Uma captura de pacotes deve se limitar aos metadados necessários e ser protegida de acordo com as regras de tratamento de dados da organização.

Para substituir um firewall, configure o novo dispositivo em paralelo quando o design permitir, valide seu endpoint público e a política de IPsec correspondente e coordene as mudanças de túnel com a configuração do Azure. Se o novo dispositivo mudar seu IP público ou as propostas compatíveis, atualize o gateway de rede local ou a política da conexão do Azure durante a janela. Mantenha a configuração anterior disponível até que os testes do aplicativo de entrada e saída sejam aprovados. Confirme que os alertas de monitoramento são acionados quando o caminho primário é desativado deliberadamente em um teste controlado.

### Compare os sintomas e as camadas prováveis

| Sintoma | Primeiras evidências a coletar | Área provável |
| --- | --- | --- |
| Conexão desconectada | Acessibilidade do peer e logs de IKE | Endpoint, chave ou negociação IKE |
| Conectado, nenhuma sub-rede funciona | Rotas efetivas e as duas tabelas de rotas | Prefixo ou caminho de retorno |
| Um prefixo falha | Seletores, anúncios de BGP, rotas específicas | Filtragem de prefixo ou configuração desatualizada |
| Uma porta do aplicativo falha | NSG, firewall e regras do host | Política de segurança ou listener do serviço |
| O tráfego falha durante o failover | Estado dos dois túneis e convergência das rotas | Configuração de redundância ou borda remota |

## Armadilhas comuns

- **Tratar o status conectado como prova de acessibilidade do aplicativo.** Verifique uma origem, um destino, uma porta e o caminho de retorno reais.
- **Alterar as configurações de criptografia antes de verificar as rotas.** Primeiro determine se o IKE está estabelecido e se a rota correta foi selecionada.
- **Atualizar apenas o lado do Azure.** Os endpoints dos peers, os parâmetros de política e as rotas precisam estar de acordo nos planos de mudança dos administradores dos dois lados.
- **Ignorar as rotas de retorno.** Firewalls com estado podem descartar tráfego assimétrico mesmo que a solicitação chegue à rede remota.
- **Supor que o Azure Extended Network seja uma solução universal para sobreposição.** Confirme o cenário compatível específico e os limites do design na documentação atual do Learn.
- **Não testar os caminhos em espera.** Um diagrama redundante não comprova que o failover, a convergência das rotas e a recuperação do aplicativo funcionam.

## Foco no exame

- Trabalhe da negociação do túnel até a seleção de rotas, a filtragem de segurança e a resposta do aplicativo.
- Reconheça quando uma incompatibilidade de política de IPsec/IKE é plausível e quando as evidências de rota apontam para outra causa.
- Diferencie prefixos desatualizados, problemas de seletores e falhas no caminho de retorno.
- Trate o Azure Extended Network como uma subcompetência de escopo específico que exige uma verificação própria da documentação atual.
- Selecione diagnósticos que distingam o estado da conexão no plano de controle da integridade real do plano de dados.

## Resumo

- A solução de problemas de S2S separa a acessibilidade do peer, a negociação de IKE/IPsec, o roteamento, a filtragem e a integridade do aplicativo.
- Um túnel conectado ainda pode falhar devido a anúncios de rota ou à falta de rotas de retorno.
- Os valores personalizados da política de IPsec/IKE precisam ser compatíveis e corresponder à configuração do peer.
- Compare as rotas efetivas e as tabelas de rotas remotas antes de alterar as configurações criptográficas.
- Verifique os pré-requisitos e a topologia do Azure Extended Network na documentação oficial atual.
- Um teste de failover planejado deve comprovar o caminho do aplicativo, não apenas o estado de um segundo túnel.
