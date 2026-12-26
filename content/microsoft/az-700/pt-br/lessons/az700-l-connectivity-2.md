---
id: az700-l-connectivity-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: pt-br
title: Planejar o acesso VPN ponto a site
summary: Escolher opções compatíveis de túnel e autenticação ponto a site e validar pools de endereços, perfis de cliente, rotas e DNS.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Select an appropriate virtual network gateway SKU for point-to-site VPN requirements
  - Select and configure a tunnel type
  - Select an appropriate authentication method
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - A P2S connection is established by starting it from the client computer
  - Install the client certificate on each connecting client computer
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
Uma empresa de consultoria precisa que engenheiros acessem sub-redes privadas do Azure a partir de laptops gerenciados enquanto viajam. A equipe de segurança exige autenticação individual, configuração controlada dos clientes e um processo claro para renovação de certificados. Um piloto se conecta com sucesso em um laptop, mas falha em outro porque o cliente tem um sistema operacional diferente e uma opção de túnel incompatível. Você precisa selecionar um projeto ponto a site e criar uma implantação repetível para os clientes.
:::

## O que você precisa saber

### Entender o caminho ponto a site

Uma VPN ponto a site (P2S) cria uma conexão criptografada entre um cliente individual e um gateway de rede virtual do Azure. O cliente recebe um endereço VPN do pool de endereços configurado. O Azure encaminha o tráfego desse cliente para a VNet selecionada e as redes conectadas, de acordo com as rotas do gateway e da rede. O pool não pode se sobrepor à VNet, às redes locais nem a outros pools de clientes que participem do mesmo ambiente roteado.

O acesso P2S é útil para usuários móveis ou remotos que precisam de conectividade de rede privada sem um dispositivo de borda dedicado para conexão site a site. Ele não substitui automaticamente os controles de acesso no nível da aplicação. Mesmo conectado, o cliente ainda precisa de rotas, resolução de DNS e autorização para acessar o serviço desejado. Limite os intervalos de endereços e as regras de rede às necessidades do negócio e monitore os eventos de entrada no gateway e nos clientes.

A SKU e a configuração do gateway limitam os tipos de túnel e os recursos que podem ser habilitados. Consulte a matriz de suporte atual do Azure VPN Gateway para a SKU selecionada, os sistemas operacionais e o tipo de autenticação. Não deduza o suporte com base apenas no aplicativo cliente. Um pacote de cliente gerado para um tipo de túnel pode não incluir a configuração correta para outro.

### Escolher o tipo de túnel e a autenticação em conjunto

O Azure P2S oferece suporte a vários protocolos de túnel, com variações conforme a plataforma e a configuração do gateway. O OpenVPN usa TLS e costuma ser útil quando os clientes precisam de amplo suporte entre plataformas ou de autenticação do Entra ID. O IKEv2 é uma opção baseada em IPsec com requisitos específicos de suporte do sistema operacional. O SSTP tem suas próprias restrições de cliente e plataforma. Escolha com base nos clientes necessários, no método de autenticação, na política de rede e nos recursos do gateway. Em seguida, verifique a tabela de suporte atual.

A autenticação determina como o Azure valida o usuário ou dispositivo que está se conectando. A autenticação por certificado usa um certificado raiz confiável configurado no gateway e um certificado de cliente instalado em cada dispositivo. O certificado de cliente deve encadear até o certificado raiz confiável e estar válido. Esse método exige processos seguros de emissão, distribuição, renovação e revogação. Um perfil de cliente copiado sem um certificado válido não é suficiente.

A autenticação do Microsoft Entra ID oferece entrada baseada em identidade para configurações compatíveis com OpenVPN. Ela exige a configuração correta do gateway, as definições do locatário e um cliente VPN compatível. Os administradores devem validar os requisitos documentados de público-alvo e cliente, em vez de presumir que qualquer dispositivo associado ao Entra pode se conectar. O Acesso Condicional e a atribuição de usuários devem ser planejados junto com a configuração de identidade, mas não substituem a segmentação no nível da rede.

A autenticação RADIUS delega a autenticação de usuários a um servidor RADIUS. O gateway do Azure precisa estar configurado para acessar o ponto de extremidade RADIUS, e as configurações do cliente e do servidor precisam estar alinhadas. Isso pode se integrar a uma plataforma de autenticação existente, mas acrescenta uma dependência da disponibilidade do servidor e da conectividade de rede. Planeje um serviço RADIUS redundante e teste o fluxo completo, incluindo o gerenciamento do segredo compartilhado, antes da implantação.

### Configuração e roteamento do cliente

Depois de configurar o P2S, baixe ou gere o perfil do cliente VPN usando o fluxo de trabalho compatível do portal, PowerShell ou CLI. O pacote pode incluir configurações para sistemas operacionais e tipos de túnel compatíveis. Distribua somente o perfil relevante. Proteja as chaves privadas e os certificados de cliente e forneça instruções de instalação adequadas à plataforma do dispositivo gerenciado.

As rotas do cliente determinam quais destinos usam a VPN. Dependendo do projeto, o cliente pode enviar o tráfego dos prefixos do Azure pelo túnel enquanto o tráfego comum da Internet permanece local, ou encaminhar um conjunto mais amplo de tráfego pelo Azure. Revise deliberadamente o comportamento de túnel dividido. Se os nomes DNS não forem resolvidos, embora a conectividade por IP funcione, inspecione a configuração DNS do cliente e os servidores DNS acessíveis pelo túnel. Um túnel funcional não garante que o cliente tenha recebido o sufixo DNS ou o resolvedor esperado.

Quando um prefixo de VNet ou de uma rede conectada for alterado, atualize o gateway e gere novamente ou redistribua a configuração do cliente se o fluxo de trabalho documentado exigir isso. Perfis antigos podem não incluir novas rotas ou podem apontar os usuários para uma configuração desatualizada do gateway. Versione os pacotes de cliente e registre a data, o túnel compatível e a política de validade dos certificados. Não envie chaves privadas por e-mail nem as armazene em uma pasta pública compartilhada.

### Decidir com uma matriz de requisitos

| Requisito | Pergunta de projeto | Evidência antes da implantação |
| --- | --- | --- |
| Clientes gerenciados Windows e macOS | Quais protocolos de túnel são compatíveis com cada sistema operacional? | Matriz atual de suporte do cliente e do gateway do Azure |
| Identidade individual e política centralizada | A autenticação do Entra é compatível com o túnel selecionado? | Requisitos de configuração do locatário, cliente e gateway |
| Infraestrutura de autenticação existente | O RADIUS pode ser acessado pelo gateway de forma confiável? | Conectividade, redundância e processo para o segredo compartilhado |
| Confiança específica por dispositivo | Os certificados podem ser emitidos e revogados com segurança? | Procedimentos de confiança da raiz, renovação e revogação |
| Acesso somente ao Azure | Quais prefixos de VNet e configurações DNS os clientes precisam receber? | Perfil gerado e teste completo de resolução de nomes |
| Inspeção ampla de tráfego | O tráfego dos clientes destinado à Internet deve passar pelo Azure? | Projeto de rotas, capacidade do firewall e responsabilidade operacional |

## Como funciona na prática

A empresa de consultoria oferece suporte a laptops Windows e a uma frota menor de macOS. Primeiro, a equipe registra as sub-redes do Azure necessárias, os prefixos locais, o pool de endereços dos clientes e os servidores DNS. Ela verifica se `172.30.240.0/24` está disponível em todos os ambientes conectados. O administrador confirma que a SKU selecionada do gateway VPN é compatível com a configuração escolhida de OpenVPN e autenticação do Entra na região de destino. Só então a equipe habilita o P2S e configura o pool de endereços e as definições de autenticação.

O fluxo de trabalho do portal é: abrir o gateway de rede virtual, selecionar Point-to-site configuration, configurar o pool de endereços, escolher um tipo de túnel e um método de autenticação compatíveis, salvar e baixar o perfil do cliente. Os rótulos exatos podem mudar, então consulte o guia atual do Learn ao executar uma alteração de produção. O perfil gerado é testado em um dispositivo gerenciado de cada sistema operacional antes da implantação por meio do gerenciamento de pontos de extremidade.

Uma lista de verificação do piloto separa conexão de acesso ao serviço:

```text
1. Instale o cliente VPN aprovado e o perfil atual.
2. Autentique-se com a identidade atribuída ou o certificado emitido.
3. Confirme que o cliente recebe um endereço de 172.30.240.0/24.
4. Confirme que a rota privada esperada do Azure usa a interface VPN.
5. Resolva o nome do serviço interno usando o resolvedor pretendido.
6. Conecte-se à porta de aplicação aprovada.
7. Desconecte e confirme que a rota do cliente foi removida.
```

Se a autenticação do usuário for bem-sucedida, mas o nome da aplicação não for resolvido, verifique as configurações do servidor DNS e a rota até esse resolvedor. Se o DNS resolver o nome e a conexão atingir o tempo limite, inspecione os NSGs, as regras de firewall, as rotas efetivas e o listener da aplicação. Se um dispositivo não conseguir estabelecer um túnel, compare a versão do sistema operacional, a versão do cliente, o túnel selecionado, a validade do certificado e o horário do perfil gerado com os do dispositivo que funciona.

Para autenticação por certificado, emita um certificado de cliente individual pela PKI aprovada pela organização. Instale o certificado raiz emissor na configuração do gateway, carregue a cadeia de certificados pública do cliente conforme exigido pelo fluxo de trabalho compatível e instale o certificado de cliente com sua chave privada no dispositivo gerenciado. Mantenha registros de emissão e revogação. Para autenticação do Entra, conceda acesso somente aos usuários necessários e valide a entrada usando o cliente oficial e a configuração do locatário. Para RADIUS, teste a conectividade entre o gateway e o servidor e verifique os logs de autenticação antes de ampliar o piloto.

Quando a equipe atualiza um prefixo de endereço, cria uma nova versão do perfil, testa-a nos dispositivos piloto e depois a implanta na frota. Ela anuncia a data de desativação do perfil antigo e remove os pacotes desatualizados da distribuição. O manual de operações inclui um procedimento de reversão e um contato de suporte, mas não publica credenciais compartilhadas nem chaves privadas.

:::predict Um laptop gerenciado conecta por P2S, mas um segundo sistema operacional falha com uma opção de túnel incompatível. O que deve ser padronizado na implantação?
Escolha um tipo de túnel compatível com cada plataforma cliente e combine-o com o método de autenticação exigido. Publique um perfil testado com pool de endereços, rotas, DNS e instruções de renovação aprovados; depois valide cada sistema operacional no piloto.
:::

:::warning Armadilhas comuns
- **Selecionar um túnel apenas por preferência.** Confirme o suporte entre a SKU do gateway, a opção de autenticação e cada sistema operacional cliente.
- **Sobrepor o pool de clientes.** Verifique-o em relação aos intervalos do Azure, do datacenter, das filiais e de outros acessos remotos.
- **Tratar uma entrada bem-sucedida como autorização de rede.** Teste rotas, DNS, NSGs, firewalls e permissões da aplicação de forma independente.
- **Distribuir perfis desatualizados.** Versione a configuração gerada e emita-a novamente quando as configurações do gateway ou os requisitos de rota mudarem.
- **Usar certificados sem controles de ciclo de vida.** Defina os processos de emissão, proteção, validade, renovação e revogação antes de uma implantação ampla.
- **Presumir que a autenticação do Entra funciona com qualquer protocolo de cliente.** Valide o túnel e o fluxo de trabalho do cliente específicos na documentação atual da Microsoft.
:::

:::exam-lens Foco no exame
- Selecionar um tipo de túnel P2S com base nos requisitos da plataforma cliente e dos recursos.
- Comparar a autenticação por certificado, Microsoft Entra ID e RADIUS e suas dependências.
- Identificar a compatibilidade da SKU do gateway e do sistema operacional como restrições de projeto.
- Entender o pool de endereços do cliente, as rotas, o DNS e o perfil de configuração gerado.
- Diagnosticar falhas no cliente separadamente de falhas de autenticação, gateway e caminho até a aplicação.
:::

## Resumo

- O P2S oferece a clientes remotos individuais um caminho criptografado até um gateway VPN do Azure.
- O pool de endereços dos clientes deve ser planejado considerando todas as redes roteadas.
- O tipo de túnel, a SKU do gateway, a autenticação e o sistema operacional cliente precisam ser compatíveis.
- A autenticação por certificado, Entra ID e RADIUS exige configurações e operações diferentes.
- Os perfis gerados, as rotas, o DNS e a política da aplicação afetam a experiência final do usuário.
- Teste cada plataforma cliente e todo o caminho até o serviço antes de uma implantação ampla.
