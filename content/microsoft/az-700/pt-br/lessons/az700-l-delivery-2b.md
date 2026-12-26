---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: pt-br
title: Configurar TLS e o comportamento de reescrita do Application Gateway
summary: Escolha onde o TLS é encerrado, mantenha a criptografia segura do backend quando necessário e aplique regras de reescrita no ponto correto
  do processamento da solicitação.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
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
Um portal de saúde transferiu seu endpoint TLS público para o Application Gateway. Uma análise de conformidade constata que o tráfego do gateway para o serviço de registros de pacientes ainda usa HTTP, e um aplicativo legado também precisa que um cabeçalho de resposta seja adicionado e que um caminho de URL antigo seja mapeado para uma nova rota. O engenheiro de rede deve corrigir a segurança do transporte e manter as reescritas restritas o suficiente para não alterar solicitações não relacionadas.
:::

## O que você precisa saber

### O TLS é configurado nos dois lados do gateway

Um listener HTTPS aceita o tráfego criptografado dos clientes e usa um certificado para encerrar o TLS no Application Gateway. O encerramento permite que o gateway inspecione atributos de solicitações HTTP para decisões de roteamento e política. A conexão com o backend é configurada de forma independente nas configurações de backend. Se o backend também usar HTTPS, a criptografia continua do gateway até o servidor. Isso é TLS de ponta a ponta em duas sessões TLS separadas, não um único handshake ininterrupto do cliente ao backend.

O certificado do listener deve corresponder ao nome do host público e ser válido para a confiança dos clientes. O HTTPS do backend exige que o Application Gateway consiga estabelecer e validar a conexão com o backend de acordo com sua configuração e os requisitos da plataforma. O tratamento do nome do host é importante porque o backend pode selecionar um site com base no SNI do TLS ou no cabeçalho HTTP Host. Use uma configuração deliberada de nome de host do backend quando o endereço do pool for um IP ou um nome interno diferente do nome público do site. Não resolva uma incompatibilidade de certificado desabilitando a validação sem um projeto de segurança aprovado.

As configurações de HTTP também definem a porta do backend, o tempo limite da solicitação, a afinidade, o esgotamento de conexões e outros comportamentos de conexão. A porta de frontend e a porta de backend não precisam ser iguais. Por exemplo, um listener público pode aceitar 443 e se conectar a um backend na porta 8443, desde que o serviço e as regras de segurança de rede permitam. Documente os dois trechos separadamente para evitar a suposição de que o TLS do listener criptografa automaticamente o tráfego do backend.

### Os conjuntos de reescrita alteram dados HTTP

As regras de reescrita podem adicionar, remover ou atualizar cabeçalhos de solicitação e resposta, além de reescrever valores do caminho da URL ou da cadeia de consulta. Um conjunto de regras de reescrita é associado a uma regra de roteamento. As condições inspecionam dados de solicitação ou resposta e determinam se uma ação será executada. Isso é útil para adicionar um cabeçalho de correlação, remover um cabeçalho que identifica o servidor ou mapear um caminho legado para uma rota do backend sem alterar a URL exibida ao cliente.

Não confunda reescritas com redirecionamentos. Uma reescrita altera o que o Application Gateway envia dentro do fluxo da solicitação. Um redirecionamento retorna uma resposta que instrui o cliente a fazer uma nova solicitação para outra URL. Isso afeta a barra de endereço do navegador, os caches, os links relativos e o comportamento do aplicativo. As expressões e condições de reescrita de URL devem ser testadas com caminhos codificados, cadeias de consulta e cabeçalhos que podem estar ausentes. Evite padrões amplos que reescrevam arquivos estáticos ou verificações de integridade inesperadamente.

A ordem das operações afeta o resultado. Uma condição deve avaliar o valor original ou atual pretendido, e o backend de destino deve aceitar o caminho reescrito. Uma reescrita de cabeçalho de resposta não pode corrigir um handshake TLS do backend, pois ocorre depois que existe uma resposta do backend. Da mesma forma, uma reescrita de URL não altera a resolução de DNS nem cria um endpoint. Vincule cada transformação a uma regra de roteamento específica e use uma matriz de testes para solicitações correspondentes e não correspondentes.

### Compare ações de TLS e de URL

| Requisito | Configuração | Efeito |
| --- | --- | --- |
| Criptografar do navegador ao gateway | Listener HTTPS com certificado | O TLS termina no gateway |
| Criptografar do gateway ao backend | Configuração HTTPS do backend | Uma conexão TLS separada protege o trecho até o backend |
| O site do backend precisa de um host específico | Comportamento do nome de host do backend | Alinha a identidade da conexão ao tratamento do host pelo aplicativo |
| Alterar um cabeçalho antes do encaminhamento | Reescrita de cabeçalho de solicitação | O backend recebe o cabeçalho modificado |
| Alterar um cabeçalho enviado ao cliente | Reescrita de cabeçalho de resposta | O cliente vê o cabeçalho de resposta modificado |
| Alterar a URL do backend sem navegação no navegador | Reescrita de URL | O gateway encaminha um caminho ou uma consulta alterados |
| Enviar o navegador para outra URL | Ação de redirecionamento | O cliente faz uma nova solicitação ao destino |

## Como funciona na prática

O listener do portal aceita HTTPS para `records.fabrikam.example` na porta 443. O certificado está associado ao listener. O serviço de backend escuta em HTTPS na porta 8443 e apresenta um certificado para `records.internal.fabrikam.example`. O operador configura HTTPS do backend na porta 8443 e define o comportamento do host do backend para o nome interno esperado por esse serviço. O grupo de segurança de rede permite que a sub-rede do gateway acesse a porta 8443, e a sonda usa os mesmos requisitos de protocolo e host.

O gateway não será considerado íntegro apenas porque a VM responde a ping. O engenheiro valida a cadeia de certificados e o nome do backend, verifica o valor de host configurado e confirma que a sonda de integridade alcança o endpoint de prontidão pretendido. Se o serviço usar uma autoridade de certificação privada, a equipe segue a configuração de confiança compatível com a geração e o SKU do gateway. Ela não recorre silenciosamente a HTTP sem criptografia para deixar a sonda verde.

O aplicativo legado recebe `/member/records/v1?id=42` de clientes antigos, mas agora o backend atende `/records?id=42`. Uma condição de reescrita de URL corresponde ao prefixo do caminho antigo e altera apenas o componente de caminho. A cadeia de consulta é preservada. A regra de roteamento continua associada ao mesmo pool e à mesma configuração de backend. O engenheiro testa o caminho antigo, um caminho moderno, uma cadeia de consulta com vários parâmetros e uma solicitação sem o parâmetro opcional.

Um cabeçalho de resposta adicional é adicionado para dar suporte a um sistema de monitoramento subsequente. A regra verifica o status da resposta ou outra condição relevante antes de definir o cabeçalho. A equipe confirma que a ação não substitui involuntariamente um cabeçalho de segurança existente. Pela semântica de HTTP, os nomes dos cabeçalhos não diferenciam maiúsculas de minúsculas, mas a regra configurada ainda deve usar uma grafia consistente para facilitar a revisão. O editor do conjunto de regras de reescrita do portal expõe condições e ações; os modelos de implantação podem codificar as mesmas relações entre recursos para permitir implantações repetíveis.

A matriz de validação inclui um handshake TLS externo, a inspeção do nome do host e da validade do certificado, o status da sonda do backend, uma reescrita correspondente, uma solicitação não correspondente e o log de acesso do aplicativo mostrando o caminho final do backend. Durante a implantação, um nome de host canário usa o novo conjunto de regras. Se uma reescrita enviar tráfego válido para uma rota inexistente, remova a associação da reescrita ou restaure o conjunto anterior, mantendo o listener e o pool de backend. Isso limita a reversão ao comportamento alterado.

:::predict O listener `records.fabrikam.example` conclui o TLS do cliente, mas as solicitações ao serviço records falham depois que a conexão do gateway ao backend mudou para HTTPS na porta 8443. O certificado do backend nomeia `records.internal.fabrikam.example`. Que verificações separam um problema de identidade TLS de um problema de reescrita?
Primeiro examine as evidências de TLS do backend: confirme que a configuração usa HTTPS na porta 8443, que o comportamento de host configurado corresponde ao certificado e à expectativa do serviço e que o probe usa o host e o caminho de prontidão exigidos. Confirme que a sub-rede do gateway alcança essa porta. Depois examine o log da aplicação para o caminho do backend e compare uma solicitação legada com outra que não corresponda à condição. Uma reescrita só afeta solicitações que atendem à condição, e uma ação de cabeçalho de resposta não corrige um handshake que falhou antes de existir uma resposta do backend. Preserve a cadeia de consulta se a regra alterar somente o caminho. Essa sequência determina se a falha ocorre durante a conexão com o backend ou depois que a solicitação chega à aplicação.
:::

:::warning Armadilhas comuns
- Presumir que um listener HTTPS criptografa automaticamente o trecho do gateway ao backend.
- Configurar HTTPS do backend sem alinhar as expectativas de nome do host, certificado, porta e sonda.
- Usar uma reescrita de URL quando o requisito é fazer o cliente navegar para um novo endereço.
- Alterar um cabeçalho de resposta para tentar corrigir uma falha que ocorre antes de existir uma resposta do backend.
- Reescrever um padrão de caminho amplo que também abranja verificações de integridade ou recursos estáticos.
- Esquecer de preservar ou transformar intencionalmente os parâmetros de consulta durante uma reescrita de URL.
:::

:::exam-lens Foco no exame
- Trate o TLS do listener e o TLS do backend como decisões de configuração independentes.
- Alinhe o nome do host e o comportamento da porta do backend ao certificado e ao aplicativo do backend.
- Diferencie uma reescrita interna de URL de um redirecionamento visível ao cliente.
- Identifique os casos de uso e as condições de reescrita de cabeçalhos de solicitação e resposta.
- Valide as reescritas com tráfego correspondente e não correspondente.
:::

## Resumo

- Um listener HTTPS encerra a sessão TLS do cliente no Application Gateway.
- As configurações HTTPS do backend criam uma conexão criptografada separada entre o gateway e o servidor.
- As configurações de nome do host, certificado, porta e sonda devem estar alinhadas para que os backends TLS fiquem íntegros.
- Os conjuntos de reescrita podem modificar cabeçalhos e componentes de URL dentro de uma regra de roteamento.
- Os redirecionamentos solicitam que o cliente faça uma nova solicitação; as reescritas, não.
- Condições restritas e uma matriz de testes focada reduzem transformações indesejadas.
