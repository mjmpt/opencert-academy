---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: pt-br
title: 'Proteger as origens do Front Door com Private Link  '
summary: 'Use o Private Link do Front Door Premium para origens compatíveis, conclua a aprovação, verifique o TLS e a integridade e impeça o acesso
  direto que contorne o Front Door.  '
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
A equipe de segurança aprova o Front Door para um portal de clientes somente se o aplicativo Web não tiver um caminho de entrada público. O nome de host atual do App Service aceita solicitações diretas, o que permitiria que alguém contornasse as políticas do Front Door. A equipe escolheu o Front Door Premium e solicita que você conecte a origem usando o Private Link e, em seguida, comprove que a conexão privada foi aprovada e que o nome de host público não pode ser usado para contornar a borda.
:::

## O que você precisa saber

### Uma origem privada altera o limite de confiança

Um ponto de extremidade público do Front Door e uma origem privada atendem a lados diferentes da conexão. Os clientes continuam acessando o Front Door pela borda pública. O Front Door Premium estabelece uma conexão privada com uma origem compatível por meio do Azure Private Link. A origem não precisa aceitar tráfego público arbitrário do aplicativo para que o caminho do Front Door funcione. Isso pode reduzir a superfície de ataque exposta e manter o tráfego da origem na rede backbone da Microsoft, mas não substitui a autenticação nem a autorização do aplicativo.

A integração da origem segue um fluxo de provedor e consumidor. O Front Door solicita uma conexão do Private Link para a origem. O recurso de destino recebe uma solicitação de conexão de ponto de extremidade privado que precisa chegar ao estado aprovado. Até que a aprovação e o provisionamento sejam concluídos, a rota pode informar erros de origem mesmo quando a configuração do perfil e da rota parece correta. A aprovação é uma decisão explícita de segurança. O proprietário do serviço deve verificar o perfil solicitante e o recurso antes de aceitar uma solicitação inesperada.

O suporte ao Private Link depende do tipo de origem e da disponibilidade na região. A configuração do grupo de origens identifica a localização do Private Link e os detalhes do recurso de destino necessários para a integração compatível. Não copie uma configuração de um tipo de recurso não relacionado. Confirme na documentação atual do Front Door o destino exato compatível, como App Service, Storage ou outro, e as restrições regionais correspondentes. Um ponto de extremidade privado conectado a um serviço em outro contexto não é automaticamente equivalente à conexão gerenciada do Front Door com a origem.

### Configure a origem de forma deliberada

Uma origem do Front Door tem um nome de host de back-end e um cabeçalho de host da origem. O nome de host identifica onde o Front Door estabelece a conexão. O cabeçalho de host informa ao aplicativo qual site ou locatário deve tratar a solicitação. A validação do nome do assunto TLS verifica se o certificado da origem corresponde ao host esperado. Esses valores costumam ser iguais, mas o roteamento personalizado do aplicativo pode exigir outro cabeçalho de host. Registre ambos os valores no plano de alteração e teste com o proprietário do aplicativo.

Ao habilitar o Private Link para uma origem, selecione o destino e a região compatíveis, salve a configuração e aguarde a solicitação de conexão correspondente no destino. Um administrador com as permissões necessárias no recurso analisa e aprova a solicitação. Em seguida, o Front Door provisiona o caminho privado gerenciado. Considere a sequência assíncrona. Salvar a configuração da origem não comprova que a conexão foi aprovada, e uma conexão aprovada não comprova que o aplicativo responde corretamente.

As sondas de integridade da origem precisam alcançar o back-end pelo caminho de origem configurado. Uma sonda que use um cabeçalho de host ou caminho rejeitado pelo aplicativo pode marcar a origem como não íntegra. Por outro lado, uma resposta genérica de uma página padrão pode gerar um falso positivo. Crie um caminho de prontidão que retorne deliberadamente um status de sucesso somente quando a instância puder atender à carga de trabalho pretendida. Quando o aplicativo tiver dependências regionais, evite permitir que a falha de uma única dependência regional marque todas as origens como não íntegras, a menos que esse seja o sinal de failover pretendido.

### Proteja contra acessos que contornem o Front Door

O Private Link protege o caminho entre o Front Door e a origem, mas as configurações de acesso à rede pública da origem continuam fazendo parte do projeto. Para uma origem do App Service, configure as restrições de acesso ou os controles de rede compatíveis para que os clientes não possam usar o nome de host público do aplicativo como rota alternativa. Valide isso com uma solicitação de uma rede que não seja o Front Door. O resultado esperado deve corresponder à política, normalmente com a conexão direta negada. Não teste desabilitando todo o acesso à origem antes que a conexão gerenciada do Front Door seja aprovada, pois isso pode causar uma falsa interrupção durante a configuração.

Mantenha claras as funções do DNS. O DNS público do nome de host do cliente aponta para o Front Door. O nome de host do App Service ainda pode ser resolvido publicamente mesmo quando o acesso ao aplicativo está restrito. A resolução de nomes não concede acesso. A validação de segurança deve testar tanto a resolução quanto uma tentativa de conexão. Para uma origem privada, valide a integridade do Front Door e o comportamento do aplicativo pelo nome de host do cliente e, em seguida, teste o acesso direto à origem a partir de um cliente externo.

Faça uma implantação em etapas. Crie o perfil e a origem do Front Door em um ambiente de não produção, inicie e aprove a conexão, verifique a integridade da origem e teste a rota pública. Depois, aplique as restrições à origem e repita os testes positivos e negativos. Durante a entrada em produção, monitore a aprovação da conexão, o status de integridade, o estado do TLS e os logs do aplicativo. Mantenha um plano de reversão que restaure a rota ou a política anterior da origem sem deixar uma origem amplamente acessível pela rede pública por tempo indeterminado.

### Compare as opções de proteção da origem

| Requisito | Opção | O que ela estabelece |
| --- | --- | --- |
| A origem pode permanecer pública, mas deve aceitar apenas tráfego do Front Door | Controles compatíveis de restrição da origem | Filtra solicitações diretas usando a abordagem documentada para o Front Door |
| A origem deve ter uma conexão de rede privada com o Front Door | Origem do Private Link Premium | Usa uma conexão privada aprovada para tipos de origem compatíveis |
| O TLS do back-end deve validar a identidade do serviço | Protocolo HTTPS da origem e validação do certificado | Protege e autentica o trecho até a origem |
| O aplicativo tem várias regiões | Grupo de origens com sondas e prioridade ou peso | Controla a elegibilidade com base na integridade e na distribuição ou no failover |
| O aplicativo deve rejeitar solicitações diretas | Controles de acesso à rede da origem e teste negativo | Impede que um nome de host público contorne a entrada pretendida |

## Como funciona na prática

Um tíquete de alteração abrange `app-prod` na Europa Ocidental. O aplicativo atende `portal.contoso.example` por meio do Front Door. O perfil do Front Door é Premium porque o requisito de segurança especifica acesso privado à origem. O engenheiro cria um grupo de origens e configura a origem do App Service usando o destino documentado do Private Link e uma região compatível com o Private Link. O engenheiro habilita HTTPS até o back-end e registra o cabeçalho de host da origem usado pelo aplicativo.

O proprietário do perfil salva a origem. O proprietário do App Service verifica a conexão de ponto de extremidade privado pendente no recurso de destino e confirma que a solicitação corresponde ao perfil e ao ambiente do Front Door aprovados. O proprietário aprova a solicitação. O engenheiro de rede aguarda a conclusão da conexão e do provisionamento da origem e, em seguida, verifica a integridade do grupo de origens. Se a verificação de integridade falhar, o engenheiro compara o protocolo, o caminho, o cabeçalho de host e a resposta configurados para a sonda com um teste direto de prontidão do aplicativo. Ele não afrouxa as restrições de acesso como primeira medida de solução de problemas.

Em seguida, o engenheiro configura a rota do cliente e associa o domínio personalizado validado. O registro DNS público direciona o tráfego do cliente ao Front Door. HTTPS é obrigatório tanto do cliente ao Front Door quanto do Front Door à origem. O engenheiro testa o caminho normal e uma tentativa deliberada de acesso direto à origem a partir de uma rede externa controlada. A solicitação direta deve ser negada, enquanto a solicitação pelo Front Door retorna a página esperada e registra a solicitação encaminhada nos logs do aplicativo.

Uma pequena matriz de solicitações ajuda a evitar uma aprovação ambígua:

```text
Teste 1: https://portal.contoso.example/ pelo Front Door -> esperado 200
Teste 2: hostname público do App Service de um cliente externo -> esperado: negado
Teste 3: probe de integridade da origem do Front Door -> esperado: saudável
Teste 4: solicitação HTTP ao hostname do cliente -> esperado: redirecionamento para HTTPS
```

O relatório de teste inclui data e hora, rede de origem, nome de host, status e estado de integridade do Front Door. Um código de status sozinho não basta se uma página de erro personalizada ocultar uma falha da origem. Compare os cabeçalhos da resposta e os logs do aplicativo. Se o teste 1 falhar e o teste 3 estiver não íntegro, investigue a conectividade da origem, a aprovação, as configurações da sonda e o TLS. Se o teste 3 estiver íntegro, mas o teste 1 retornar o site errado, investigue o cabeçalho de host e a associação do domínio à rota. Se o teste 2 for bem-sucedido de forma inesperada, a restrição da origem está incompleta, mesmo que o caminho principal do cliente funcione.

Durante uma interrupção, verifique se a conexão ainda está aprovada e provisionada antes de recriar recursos. Recriar uma origem pode gerar uma solicitação de conexão pendente diferente e deixar aprovações obsoletas. Mantenha a identidade da origem aprovada no registro de alteração e use o estado de conexão do serviço como evidência. Evite excluir uma conexão funcional durante a resposta a um incidente, a menos que o plano de resposta exija isso.

:::predict A conexão Private Link do Front Door foi aprovada e a sonda da origem está saudável, mas um teste externo ao nome público do App Service ainda retorna a página da aplicação. A origem está protegida como pretendido?
Não. O caminho saudável pelo Front Door não comprova que o acesso direto à origem esteja bloqueado. Revise as restrições de acesso do App Service ou os controles de rede compatíveis e repita uma solicitação positiva pelo nome do cliente e uma negativa de uma rede externa. Registre ambos os resultados com origem, horário, host e estado da origem. Mantenha a autenticação da aplicação, pois um caminho privado até a origem não controla a autorização do usuário.
:::

:::warning Erros comuns
- Presumir que uma configuração de origem salva no Front Door já está conectada. Aguarde a aprovação da conexão no destino e o estado de provisionamento.
- Tratar o Private Link como um firewall de aplicativo. Mantenha os controles de identidade e autorização do aplicativo.
- Deixar aberto um caminho público para a origem depois que a rota privada estiver funcionando. Teste o acesso direto de fora do caminho do Front Door.
- Confundir o nome de host da origem, o nome do certificado e o cabeçalho HTTP de host. Valide o TLS e o roteamento do aplicativo separadamente.
- Escolher um caminho de integridade que o aplicativo não atende com o cabeçalho de host real. Teste a solicitação da sonda conforme configurada.
- Usar uma região ou um tipo de origem sem verificar o suporte atual. Confirme a integração documentada antes da janela de alteração.
:::

:::exam-lens Foco no exame
- Reconheça o Front Door Premium como o nível relevante para cenários compatíveis de origem com Private Link.
- Acompanhe a sequência assíncrona de solicitação, aprovação e provisionamento de uma origem privada.
- Diferencie o nome de host da origem, o cabeçalho de host, o comportamento da sonda e a validação do certificado TLS.
- Proteja a origem contra acessos diretos que contornem o Front Door, preservando o caminho pelo Front Door.
- Diagnostique origens não íntegras verificando a aprovação da conexão, as sondas de integridade, a associação da rota e o TLS do back-end.
:::

## Resumo

- O Private Link do Front Door oferece um caminho privado da borda até uma origem compatível.
- O recurso de destino precisa aprovar a conexão antes que a rota possa depender dela.
- A conectividade privada não substitui a autenticação do aplicativo nem as restrições de acesso à origem.
- Valide separadamente o nome de host da origem, o cabeçalho de host, a sonda e as configurações de TLS.
- Teste a rota esperada pelo Front Door e uma solicitação não autorizada de acesso direto à origem.
