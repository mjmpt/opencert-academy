---
id: sap-l-2.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.2
lang: pt-br
title: 'Certificados, segredos e criptografia em trânsito: ACM, Secrets Manager e TLS'
summary: O ACM remove a renovação manual de certificados em recursos da AWS. O Secrets Manager rotaciona credenciais e os aplicativos as buscam
  em tempo de execução. A rotação só funciona quando os clientes renovam as credenciais de forma confiável. A criptografia em trânsito deve cobrir
  segmentos internos, e não só a borda. O Parameter Store atende a configuração, o Secrets Manager atende a credenciais rotativas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager (AWS)
  checked: 2026-12-10
  expect:
  - certificate manager
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront (AWS)
  checked: 2026-12-10
  expect:
  - cloudfront
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
Um portal de clientes termina TLS com um arquivo de certificado copiado para cada servidor web. Um certificado expirado causou uma interrupção no trimestre passado, senhas de banco de dados ficam em um arquivo de propriedades no pacote de implantação, e uma API interna ainda aceita chamadas HTTP entre serviços. Você precisa de projetos de ciclo de vida de certificado, rotação de segredos e criptografia em trânsito que removam o tratamento manual de arquivos.
:::

## O que você precisa saber

### Gerenciamento de certificados com ACM

O AWS Certificate Manager provisiona, gerencia e renova certificados TLS públicos para recursos da AWS, como balanceadores de carga e distribuições CloudFront. A validação de domínio prova o controle do domínio, após o que o ACM renova automaticamente enquanto a validação permanecer vigente. Certificados privados podem ser emitidos a partir de uma autoridade certificadora privada do ACM para necessidades internas de PKI. Certificados importados continuam uma opção para casos que o ACM não consegue satisfazer. O ganho operacional é a remoção de arquivos de certificado por servidor: anexe o certificado gerenciado uma vez ao listener do balanceador de carga, e a renovação acontece sem reimplantar a frota. Alarmes de expiração em certificados não gerenciados continuam pertencendo ao monitoramento para qualquer endpoint importado ou no local.

O projeto de TLS vai além da posse do certificado. Listeners escolhem versões mínimas de protocolo e políticas de cifra, redirecionam HTTP para HTTPS onde for apropriado, e terminam no balanceador de carga ou passam adiante conforme as necessidades de inspeção. Integrações com WAF e CloudFront partem do princípio de que o TLS termina em pontos gerenciados de borda, com certificados ACM na mesma Region para balanceadores de carga ou em us-east-1 para o CloudFront. Projetos híbridos podem precisar da emissão pelo ACM Private CA para servidores no local, para que nomes internos também tenham ciclos de vida gerenciados. A resposta de exame combina a renovação gerenciada do ACM com a política de segurança do listener, em vez de prescrever o tratamento manual de certificados em instâncias.

Operações de certificado e de segredo falham com mais frequência nas bordas delas do que no serviço central. Um certificado gerenciado do ACM só renova automaticamente enquanto a validação de domínio permanecer satisfeita, então uma mudança de DNS que remove o registro de validação durante uma migração pode quebrar a renovação meses depois, sem nenhum alarme imediato, a menos que o monitoramento de expiração cubra certificados importados e gerenciados da mesma forma. Certificados internos se comportam de outro modo ainda, porque a emissão pela CA privada e a instalação em servidores continuam etapas operacionais que precisam de dono e inventário. Casos de borda de rotação de segredos espelham esse padrão: uma função Lambda de rotação que atualiza a senha do banco de dados, mas não consegue atualizar um segundo consumidor, como uma ferramenta de relatórios, deixa essa ferramenta falhando na autenticação por cronograma, o que parece um bug de aplicativo até alguém ler os logs de rotação. Os dois padrões argumentam por tratar a automação de ciclo de vida como um sistema de produção monitorado, com painéis para renovação se aproximando, falhas de rotação e anomalias de recuperação, testados em homologação com os mesmos clientes que a produção usa. O exame recompensa respostas que nomeiam o caminho de monitoramento e de teste em torno da automação, e não apenas a compra do serviço gerenciado.

### Gerenciamento de segredos e rotação

O Secrets Manager armazena credenciais como senhas de banco de dados, chaves de API e tokens OAuth como objetos de segredo criptografados sob o KMS, com políticas de rotação que atualizam o segredo em um cronograma e podem executar uma função Lambda de rotação para mudar a credencial subjacente e testar a nova. Os aplicativos recuperam segredos em tempo de execução com uma função do IAM delimitada, então as senhas saem de pacotes de implantação, imagens de contêiner e wikis. O Parameter Store no Systems Manager é o serviço irmão para valores de configuração e strings seguras, o que atende configurações que não são credenciais rotativas. A escolha de projeto é o ciclo de vida da credencial: segredos rotativos com integração a serviços favorecem o Secrets Manager, configuração simples com hierarquia e versionamento pode favorecer o Parameter Store.

O projeto de rotação deve incluir os clientes. Uma senha de banco de dados rotacionada só ajuda se todo consumidor recuperar o valor novo ou se a função Lambda de rotação atualizar os clientes de forma coordenada. Conexões reunidas em pool com a senha antiga falham após a rotação, a menos que o aplicativo renove as credenciais por cronograma ou em uma falha de autenticação. Segredos precisam de políticas de acesso por função de aplicativo, auditoria da recuperação no CloudTrail, e rótulos de estágio de versão enquanto a rotação se completa. Guardar uma senha de produção em um template do CloudFormation, em um arquivo de ambiente de contêiner ou em um repositório Git anula o serviço por completo, não importa quão forte seja a criptografia no armazenamento.

### Criptografia em trânsito como propriedade de ponta a ponta

A criptografia em trânsito protege os dados entre endpoints. TLS com certificados validados cobre cliente até balanceador de carga e serviço até serviço em HTTPS. Chamadas internas entre camadas devem usar HTTPS com certificados verificados onde o modelo de ameaça inclui observação de rede dentro da VPC, como VPCs compartilhadas e preocupações de contorno de inspeção. Endpoints de VPC mantêm o tráfego de serviços da AWS na rede da AWS, e o PrivateLink adiciona controle por política de endpoint. Caminhos Direct Connect e VPN protegem links híbridos por privacidade ou por IPsec, respectivamente. O projeto declara onde existe texto puro, mesmo que brevemente, como após a terminação TLS em um balanceador de carga antes de uma chamada ao backend, porque um revisor de conformidade perguntará exatamente isso.

Um padrão prático termina o TLS no Application Load Balancer e depois usa HTTPS do balanceador de carga até os destinos, com certificados emitidos para nomes internos, ou restringe os grupos de destino para que o segmento em texto puro fique dentro do perímetro de segurança da camada privada, com aceitação documentada. Para movimentação de dados, DataSync e Storage Gateway criptografam transferências, URLs pré-assinadas do S3 protegem o acesso a objetos, e a criptografia em envelope do KMS cobre o armazenamento. O monitoramento observa a expiração de certificados importados, erros de handshake TLS, e anomalias na recuperação de segredos. O ponto profissional está no uso em camadas: o ACM remove a dor operacional dos certificados, o Secrets Manager remove os arquivos de credencial, e a política TLS torna a criptografia em trânsito verificável em vez de presumida.

## Como funciona na prática

Mova os certificados do portal para o ACM no balanceador de carga e as senhas de banco de dados para o Secrets Manager com rotação. O bloco de comandos cria um segredo com rotação ativada para o usuário do banco de dados financeiro.

```bash
aws secretsmanager create-secret --name finance/prod/db --description "Finance production database credential" --generate-string IncludeSpace=false,SecretStringTemplate='{"username":"finance_app"}' --region us-east-1
```

Passo 1: solicite certificados gerenciados no ACM para os domínios do portal, complete a validação de domínio pelo DNS, e anexe o certificado ao listener HTTPS do balanceador de carga com uma política TLS moderna e um redirecionamento de HTTP para HTTPS.

Passo 2: mova a senha do banco de dados para o Secrets Manager sob a chave KMS financeira. Conceda à função do aplicativo secretsmanager:GetSecretValue apenas nesse segredo, remova a senha do arquivo de propriedades do pacote de implantação, e rotacione a credencial exposta.

Passo 3: configure a rotação com a função Lambda dela para integração com o RDS, teste o comportamento de renovação de credenciais do aplicativo, e alarme sobre falhas de rotação e volume incomum de recuperação.

Passo 4: feche o caminho interno em texto puro. Chamadas internas entre serviços migram para HTTPS com certificados internos verificados, e o segmento restante de terminação é documentado com os controles de rede dele, para que a história da criptografia em trânsito esteja completa.

### Comparação

| Necessidade | Padrão gerenciado | Evite |
| --- | --- | --- |
| Ciclo de vida de certificado TLS público | Certificado ACM no listener do balanceador de carga | Arquivos de certificado copiados por servidor |
| Armazenamento de credencial de banco de dados | Secrets Manager com rotação agendada | Senhas em pacotes de implantação ou código |
| Valores de configuração | Strings seguras do Parameter Store do Systems Manager | Segredos reutilizados como despejos simples de configuração |
| Criptografia interna entre serviços | HTTPS com certificados validados e políticas restritas | Segurança presumida do texto puro dentro da VPC |
| Proteção de link híbrido | IPsec de VPN ou caminho privado Direct Connect | Tráfego sensível por caminhos de internet em texto puro |

:::predict A conta central de inspeção de saída informa que os dispositivos estão íntegros, mas a tabela de rotas de uma sub-rede de carga de trabalho envia o tráfego novo diretamente a um gateway NAT. Por onde o operador deve começar?
Comece pela tabela de rotas da carga de trabalho e rastreie o caminho real até o destino. A integridade dos dispositivos não comprova que a sub-rede use o caminho de inspeção. Compare a tabela de rotas, o gateway ou anexo de trânsito e a rota de retorno. Em seguida, faça uma correção controlada de roteamento com reversão aprovada. Confirme o tráfego de retorno simétrico e inspecione os registros de fluxo após a alteração. Mantenha o gateway NAT apenas onde sua função documentada for necessária e garanta que ele não contorne o limite de inspeção previsto. As evidências devem identificar a sub-rede de origem, a classe de destino, o próximo salto e o caminho observado, para que a equipe demonstre que a arquitetura aplica o projeto de saída aprovado.
:::

:::warning Armadilhas comuns
- Renovar certificados à mão em cada servidor até uma expiração causar uma interrupção.
- Manter senhas de banco de dados em pacotes de implantação depois de introduzir um armazenamento de segredos.
- Rotacionar um segredo sem projetar como as conexões de clientes em pool aprendem o valor novo.
- Terminar o TLS na borda e chamar todo o caminho de criptografado enquanto chamadas internas permanecem em texto puro.
- Conceder secretsmanager:GetSecretValue amplo em todos os segredos a toda função de aplicativo.
:::

:::exam-lens Foco do exame
- Use certificados gerenciados pelo ACM em balanceadores de carga e distribuições, com políticas TLS modernas.
- Armazene credenciais no Secrets Manager com proteção do KMS e rotação testada.
- Delimite a recuperação de segredos por função do IAM a um segredo por aplicativo.
- Projete a criptografia em trânsito para todo segmento, incluindo chamadas internas.
- Monitore a expiração de certificados importados e falhas de rotação.
:::

## Resumo

- O ACM remove a renovação manual de certificados em recursos da AWS.
- O Secrets Manager rotaciona credenciais e os aplicativos as buscam em tempo de execução.
- A rotação só funciona quando os clientes renovam as credenciais de forma confiável.
- A criptografia em trânsito deve cobrir segmentos internos, e não só a borda.
- O Parameter Store atende a configuração, o Secrets Manager atende a credenciais rotativas.
