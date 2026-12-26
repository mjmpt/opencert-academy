---
id: az700-l-connectivity-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: pt-br
title: Configurar autenticação e clientes ponto a site
summary: Configure métodos de identidade ponto a site e perfis de cliente, depois diagnostique falhas de autenticação, roteamento, DNS e específicas
  da plataforma.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Configure RADIUS authentication Configure authentication by using Microsoft Entra ID
  - Implement a VPN client configuration file
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - Install the client certificate on each connecting client computer
  - A P2S connection is established by starting it from the client computer
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-entra-gateway
  title: Configure Microsoft Entra authentication for P2S VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - using the new Microsoft-registered Azure VPN Client App ID
  - Configure P2S VPN gateway for Microsoft Entra ID authentication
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
Uma equipe de análise de dados de saúde está ampliando o acesso remoto de um pequeno piloto com Windows para dispositivos Windows e macOS. A arquitetura de segurança exige entrada com o Microsoft Entra, enquanto um grupo legado de prestadores de serviços ainda se autentica por meio de um serviço RADIUS. O perfil atual do gateway foi gerado antes da aprovação do novo pool de clientes e das configurações de DNS. Você precisa configurar o caminho de autenticação, publicar um pacote de cliente correto e solucionar relatos de usuários sem enfraquecer os controles de acesso.
:::

## O que você precisa saber

### A autenticação do Entra ID tem pré-requisitos específicos

A autenticação do Microsoft Entra ID para o Azure VPN Gateway é compatível apenas com combinações documentadas de configuração do gateway, tipo de túnel e cliente VPN. Consulte o procedimento atual do Microsoft Learn para conhecer os requisitos de locatário, gateway e cliente. O administrador configura os valores apropriados de locatário e público, habilita o túnel P2S compatível e baixa um perfil destinado a essa configuração. Um perfil genérico do OpenVPN pode não conter as configurações específicas do Entra necessárias para a entrada.

A configuração de identidade deve seguir o princípio do menor privilégio. Conceda acesso somente aos grupos que precisam de conectividade remota e revise a associação regularmente. A autenticação comprova a identidade do usuário, mas não concede automaticamente acesso a todos os aplicativos ou sub-redes. Use controles de rede e autorização de aplicativos para limitar o que um cliente autenticado pode acessar. Mantenha os eventos de falha de entrada e de conexão VPN disponíveis para a equipe de operações, evitando coletar dados pessoais desnecessários.

Uma entrada bem-sucedida no navegador ainda pode ser seguida por uma falha no túnel do cliente. Verifique se a versão instalada do Azure VPN Client é compatível com o perfil gerado e se ele foi importado corretamente. Confira a seleção do locatário, a elegibilidade da conta e quaisquer etapas documentadas de registro do cliente. Compare a configuração de um usuário com falha à de um dispositivo gerenciado conhecido como funcional, mas não copie tokens de autenticação nem segredos específicos do usuário entre dispositivos.

### A autenticação RADIUS delega a decisão

Com RADIUS, o Azure VPN Gateway envia solicitações de autenticação ao servidor RADIUS configurado. O gateway precisa ter conectividade de rede com o servidor e uma configuração correspondente, incluindo o segredo compartilhado. O serviço RADIUS precisa reconhecer o usuário que está se conectando e retornar um resultado de autorização ou rejeição. Verifique em conjunto os logs do servidor e os diagnósticos do gateway para localizar a falha. Um tempo limite sugere problemas de conectividade, firewall ou disponibilidade do serviço; uma rejeição explícita aponta para a política do usuário ou as credenciais.

Planeje a disponibilidade do RADIUS. Use a configuração compatível com servidores primário e secundário, quando aplicável, valide as rotas e as regras de segurança da sub-rede do gateway e teste o failover. Faça a rotação segura do segredo compartilhado nos dois lados. Não o inclua em um script enviado ao controle de versão nem o cole em um chamado. Se a organização não conseguir operar o caminho RADIUS de forma confiável, prefira um método de autenticação que atenda aos mesmos requisitos com menos dependências.

### Autenticação por certificado e requisitos do cliente

A autenticação por certificado depende de uma cadeia válida entre o certificado do cliente e a raiz confiável configurada para o gateway VPN. Confirme se o certificado está dentro do período de validade, se destina ao uso de autenticação exigido e se está instalado com sua chave privada no dispositivo que está se conectando. Um certificado instalado somente no repositório do usuário pode não estar visível para um cliente que espera um certificado de máquina, ou vice-versa. Siga o procedimento de importação específico da plataforma.

A revogação e a renovação precisam ser planejadas. Um laptop perdido não deve manter acesso apenas porque um arquivo de perfil foi removido de um portal. Use o processo de ciclo de vida de certificados da organização e valide como a configuração selecionada do Azure trata certificados revogados ou expirados. Se houver várias raízes confiáveis configuradas, registre quais grupos de clientes dependem de cada uma para que a desativação de uma raiz não desconecte usuários inesperadamente.

### Configurar e distribuir o perfil do cliente

O pacote de perfil faz parte da configuração de produção. Ele identifica o gateway e o comportamento da conexão, e pode conter configurações específicas do protocolo. Gere um perfil atualizado após mudanças relevantes no gateway e distribua-o por meio de ferramentas de gerenciamento de dispositivos. Os usuários não devem baixar perfis arbitrários de uma unidade compartilhada nem de um link que possa ser substituído sem revisão.

Os sistemas operacionais dos clientes diferem nos protocolos compatíveis, nos repositórios de certificados e nas etapas de importação de perfis. Mantenha instruções separadas e testadas para cada plataforma. Para OpenVPN, use o aplicativo cliente documentado pela Microsoft para o modo de autenticação selecionado. Para IKEv2 ou SSTP, verifique a compatibilidade da plataforma e a configuração necessária do cliente integrado. Mantenha as versões dos clientes atualizadas conforme a política de dispositivos e teste as atualizações em um grupo piloto.

Se o túnel completo for necessário, encaminhe o tráfego de internet do cliente pelo Azure e considere a inspeção do firewall, a conectividade de saída e a capacidade. Se o túnel dividido for usado, envie somente os prefixos privados aprovados pela VPN e documente que o tráfego comum de internet sai localmente. O comportamento do DNS deve corresponder à decisão de roteamento. Um resolvedor que não esteja acessível pelo túnel ativo não consegue resolver nomes privados. Teste um nome privado e um nome externo para confirmar o caminho esperado.

### Diagnosticar com base em evidências

Colete a categoria de identidade do usuário, o sistema operacional e a versão do cliente, a versão do perfil, o horário da conexão, o IP de cliente atribuído, o método de autenticação e o texto de erro relevante. Não peça ao usuário que envie chaves privadas, senhas ou conteúdo de tokens. Compare o evento com os diagnósticos do gateway e, no caso de RADIUS, com o registro correspondente da solicitação no servidor.

Uma falha de autenticação deve ser investigada na camada de identidade, certificado ou RADIUS. Uma falha de negociação do túnel exige verificar a compatibilidade do protocolo, a configuração do perfil e as definições do gateway. Se um cliente conectado não consegue acessar uma sub-rede, analise rotas, NSG, firewall e caminho de retorno. Uma falha na resolução de nomes privados exige verificar o servidor e o sufixo DNS. Essa ordem evita substituir um perfil de cliente funcional para resolver uma regra de aplicativo sem relação com o problema.

## Como funciona na prática

A equipe divide os usuários em dois grupos. Os funcionários usam autenticação do Microsoft Entra por meio da configuração compatível do cliente OpenVPN. Os prestadores de serviços continuam usando RADIUS enquanto seus contratos estiverem ativos. A equipe confirma que a SKU do gateway e as configurações P2S são compatíveis com as configurações exigidas e documenta qual pacote de perfil pertence a cada grupo. Também verifica se o pool de endereços é exclusivo e se os prefixos remotos e os endereços dos resolvedores DNS podem ser acessados pelos clientes.

O operador configura as definições de autenticação P2S no blade do gateway de rede virtual, salva a configuração e obtém o pacote de cliente apropriado. Os textos exatos da interface e a disposição dos downloads estão sujeitos a atualizações do produto, então o procedimento de mudança inclui links para os artigos atuais da Microsoft sobre Entra P2S e configuração de cliente. O pacote é verificado, versionado e atribuído por meio do gerenciamento de dispositivos a um pequeno grupo piloto.

A execução do piloto registra um diagnóstico mínimo:

```text
Grupo de usuários: funcionário
Cliente: Azure VPN Client, dispositivo Windows gerenciado
Versão do perfil: p2s-2026-12-12.2
Autenticação: Microsoft Entra ID
Endereço atribuído ao cliente: 172.30.240.18
Túnel: conectado
Consulta DNS privada: bem-sucedida
Teste TCP da aplicação: bem-sucedido
```

No teste com prestadores de serviços, o engenheiro de operações verifica se o gateway consegue acessar o servidor RADIUS e se o servidor registra a solicitação. A conta de teste tem autorização somente para o grupo de prestadores de serviços. A equipe faz a rotação de um segredo compartilhado de teste durante uma atividade de manutenção controlada e confirma que os dois pontos aceitam o novo valor antes de encerrar a mudança.

O guia de suporte organiza os erros pela etapa observável. Se o usuário não conseguir entrar, verifique a atribuição ao grupo e a configuração documentada de locatário e cliente. Se a entrada funcionar, mas o túnel não for estabelecido, compare o protocolo, a versão do cliente e o perfil. Se o túnel for estabelecido, mas os recursos privados falharem, inspecione as rotas e os controles de segurança. Se os nomes privados falharem, teste o endereço configurado do servidor DNS e verifique se a rota passa pela VPN. Se apenas uma plataforma falhar, compare o protocolo compatível e o repositório de certificados com os requisitos oficiais.

Quando o pool de endereços do gateway ou o servidor DNS mudar, o administrador cria uma nova versão do perfil, testa-a em cada plataforma de cliente e a implanta no grupo piloto. Uma distribuição ampla só ocorre depois que a entrada, o estabelecimento do túnel, o DNS privado e o acesso aos aplicativos funcionarem. O pacote anterior continua disponível para reversão durante o período de transição aprovado; depois, é retirado para que novos dispositivos não importem configurações desatualizadas.

### Comparar modelos de autenticação

| Método | Evidência de identidade | Principal dependência operacional | Evidência típica para diagnóstico |
| --- | --- | --- | --- |
| Microsoft Entra ID | Entrada do usuário com uma configuração de cliente compatível | Locatário, atribuição a grupos e cliente VPN compatível | Registro de entrada e versão do perfil do cliente |
| RADIUS | Decisão de autenticação do serviço RADIUS central | Conectividade do gateway e integridade do serviço RADIUS | Evento do gateway e entrada correspondente no log RADIUS |
| Certificado | Certificado do cliente vinculado à raiz confiável configurada | Emissão, proteção da chave privada, renovação e revogação | Cadeia do certificado, validade e repositório do cliente |

:::predict Usuários de Windows e macOS precisam de autenticação Entra, enquanto contratados ainda usam RADIUS; o perfil cliente gerado antecede uma mudança aprovada de pool e DNS. O que deve ser corrigido primeiro?
Confirme os pré-requisitos de autenticação do gateway e o suporte da plataforma cliente, gere o perfil com as configurações aprovadas de pool e DNS e distribua o pacote correto a cada grupo. Mantenha o caminho RADIUS dos contratados testado separadamente e preserve o escopo de acesso pretendido.
:::
```oca-lab
{
  "id": "az700-connectivity-2b-client-auth-profile",
  "type": "branch",
  "title": "Publique o perfil P2S correto para cada grupo de usuários",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "Um piloto de Windows e macOS precisa de autenticação Entra, mas o pacote atual antecede uma mudança aprovada de pool de endereços e DNS. O que a equipe deve fazer primeiro?",
      "choices": [
        {
          "label": "Edite o pacote antigo em cada laptop e deixe o perfil do gateway inalterado.",
          "verdict": "avoid",
          "outcome": "As configurações dos clientes podem divergir do gateway e entre si.",
          "explain": "O perfil precisa corresponder às configurações aprovadas do gateway. Um pacote gerado de forma repetível mantém rotas e DNS consistentes no piloto."
        },
        {
          "label": "Verifique os pré-requisitos do gateway e dos clientes, gere um novo perfil Entra com os valores aprovados de pool e DNS e teste-o.",
          "verdict": "best",
          "outcome": "O pacote corresponde à configuração aprovada atual e às plataformas cliente testadas.",
          "explain": "Um pacote cliente desatualizado pode conter configurações antigas de pool ou DNS. Confirme o suporte da plataforma e publique um perfil novo antes de distribuí-lo.",
          "next": "contractor"
        }
      ]
    },
    "contractor": {
      "prompt": "Os contratados ainda usam RADIUS. Como o caminho de acesso deles deve ser tratado durante a implantação do Entra?",
      "choices": [
        {
          "label": "Mantenha o RADIUS como caminho de autenticação documentado e testado separadamente, com o escopo pretendido de usuários e rede.",
          "verdict": "best",
          "outcome": "A migração da força de trabalho pode prosseguir sem ampliar ou interromper silenciosamente o acesso dos contratados.",
          "explain": "O cenário exige dois grupos de autenticação. Valide cada caminho e deixe explícito o escopo de acesso, sem presumir que um perfil atende a ambos."
        },
        {
          "label": "Mude os contratados para o perfil Entra sem verificar a prontidão de identidade ou a compatibilidade dos clientes.",
          "verdict": "avoid",
          "outcome": "Os contratados podem perder acesso ou receber um perfil cujos requisitos de autenticação não conseguem atender.",
          "explain": "Antes de alterar um perfil, verifique o método de autenticação, a prontidão dos usuários e o suporte do cliente para cada grupo."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Usar um perfil para o modo de autenticação errado.** Gere e distribua o pacote associado ao túnel e ao método de identidade configurados.
- **Presumir que a entrada com identidade concede amplo acesso à rede.** Aplique autorização de rede e de aplicativos após a autenticação.
- **Ignorar a conectividade com o RADIUS.** Uma política de usuário correta não ajuda se o gateway não conseguir contatar o servidor.
- **Compartilhar chaves privadas de certificados.** Emita credenciais apropriadas para cada dispositivo e proteja seu ciclo de vida.
- **Testar apenas um sistema operacional.** Valide as versões reais dos clientes, a importação de perfis e os repositórios de certificados em cada plataforma compatível.
- **Confundir o status da conexão com o sucesso do DNS ou do aplicativo.** Teste o resolvedor, o nome privado, a rota e a porta do aplicativo como etapas separadas.
:::

:::exam-lens Foco no exame
- Configure a autenticação do Entra ID, RADIUS ou por certificado somente com requisitos compatíveis de túnel e cliente.
- Identifique a função das configurações do locatário, da atribuição de usuários, da conectividade RADIUS e das raízes de certificados confiáveis.
- Selecione e distribua o pacote correto de configuração do cliente.
- Solucione problemas de entrada, estabelecimento do túnel, rotas, DNS e acesso a aplicativos como etapas distintas.
- Reconheça que os requisitos do sistema operacional e do software cliente afetam o projeto.
:::

## Resumo

- A seleção do método de autenticação introduz dependências distintas de identidade e disponibilidade.
- O P2S do Entra ID exige a combinação documentada de configuração de gateway e cliente.
- O RADIUS depende de conectividade com o servidor, configurações correspondentes e serviço disponível.
- O acesso por certificado exige raízes confiáveis, chaves privadas protegidas e gerenciamento do ciclo de vida.
- Os perfis de cliente devem corresponder ao túnel configurado e ser testados em todas as plataformas compatíveis.
- A solução de problemas deve avançar da autenticação para as verificações de túnel, rota, DNS e aplicativo.
