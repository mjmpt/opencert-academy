---
id: saa-l-1.2b
exam: saa-c03
lang: pt-br
title: "Proteger aplicações na borda: WAF, Shield, CloudFront, Cognito e segurança de APIs"
summary: "Defenda aplicações públicas contra DDoS e ataques web e controle o acesso dos usuários com AWS WAF, AWS Shield, CloudFront, Amazon Cognito e autorizadores do API Gateway."
---

## Cenário

Uma vendedora online de ingressos abre as vendas para um show muito procurado. Durante a última venda, bots bombardearam a página de login, uma tentativa de SQL injection atingiu o endpoint de busca e um ataque volumétrico deixou o site lento por um tempo. O aplicativo móvel também armazena as senhas dos usuários no próprio banco de dados, o que a equipe de segurança quer parar de fazer. Você deve proteger a borda da aplicação e mover o login dos usuários para um serviço gerenciado.

## O que você precisa saber

### Vetores de ameaça fora da AWS

O guia do exame cita ameaças como DDoS e SQL injection. Elas correspondem a camadas do modelo OSI, e a AWS oferece um serviço para cada camada.

| Ameaça | Camada | Defesa típica |
|---|---|---|
| SYN flood, reflexão UDP, DDoS volumétrico | 3 e 4 | AWS Shield, CloudFront, Route 53, Global Accelerator |
| HTTP flood, tráfego de bots | 7 | Regras baseadas em taxa do AWS WAF, Bot Control, CloudFront |
| SQL injection, cross-site scripting | 7 | Grupos de regras gerenciadas do AWS WAF |
| Credential stuffing, tomada de conta | 7 | Prevenção de tomada de conta do WAF, Cognito, MFA |
| Origem exposta | Rede | Restringir a origem ao CloudFront, grupos de segurança, sub-redes privadas |

### AWS Shield

O **Shield Standard** é ativado automaticamente para todos os clientes da AWS, sem custo extra, e protege contra ataques comuns das camadas de rede e de transporte (camadas 3 e 4). O **Shield Advanced** é uma assinatura paga que acrescenta proteção a recursos específicos (distribuições do CloudFront, zonas hospedadas do Route 53, aceleradores do Global Accelerator, Elastic Load Balancers, endereços Elastic IP), detecção e mitigação de ataques maiores, acesso à Shield Response Team, proteção de custos para cobranças de escalabilidade causadas por ataques e visibilidade de ataques quase em tempo real. No exame, o Shield Standard é a resposta padrão para "proteção básica incluída", e o Shield Advanced é a resposta quando a pergunta menciona a equipe de resposta, proteção de custos ou diagnóstico avançado de ataques.

### AWS WAF

O AWS WAF é um firewall de aplicações web que inspeciona requisições HTTP e HTTPS. Você anexa uma **ACL web** a um recurso compatível: distribuição do CloudFront, Application Load Balancer, API REST do API Gateway, API do AppSync, pool de usuários do Cognito ou serviço do App Runner. Uma ACL web contém regras e grupos de regras, cada um com uma ação: Allow (permitir), Block (bloquear), Count (contar) ou CAPTCHA/Challenge. Tipos de regra:

- **Grupos de regras gerenciadas** pela AWS (conjunto de regras principal, banco SQL, entradas conhecidamente ruins, reputação de IP) ou de vendedores do marketplace. São a forma rápida de cobrir SQL injection e cross-site scripting.
- **Regras baseadas em taxa** contam as requisições de um IP (ou de outra chave de agregação) em uma janela de tempo e bloqueiam quando o limite é ultrapassado. Elas interrompem floods HTTP simples e ataques de força bruta.
- **Regras personalizadas** correspondem a conjuntos de IPs, geografia, cabeçalhos, corpo, strings de consulta e expressões regulares.

O WAF é regional para o ALB, o API Gateway e outros, e global quando protege o CloudFront. Comece novas regras no modo Count, acompanhe os logs e só então mude para Block.

### CloudFront como camada de segurança

Servir o tráfego pelo Amazon CloudFront oculta a origem e absorve ataques volumétricos na borda. Use HTTPS entre os visualizadores e o CloudFront, e entre o CloudFront e a origem. Para uma origem S3, use o **controle de acesso à origem (OAC)** para que o bucket aceite requisições somente da distribuição e o próprio bucket continue privado. Para uma origem personalizada, como um ALB, adicione um cabeçalho secreto que a origem verifique, ou restrinja o grupo de segurança do ALB à lista de prefixos gerenciada do CloudFront. URLs assinadas e cookies assinados restringem o acesso a conteúdo pago ou privado. Restrições geográficas bloqueiam ou permitem países.

### Amazon Cognito

O Cognito gerencia o login dos clientes da sua aplicação. Ele tem duas partes:

- **Pools de usuários** (user pools) são diretórios de usuários. Eles cuidam do cadastro, do login, das políticas de senha, do MFA, da recuperação de conta, da federação com redes sociais e SAML ou OIDC, e emitem JSON Web Tokens (tokens de ID, de acesso e de atualização).
- **Pools de identidades** (identity pools) trocam um token de um pool de usuários, de um provedor social ou de outro provedor de identidade por credenciais temporárias da AWS, para que um aplicativo móvel chame o S3 ou o DynamoDB diretamente com permissões restritas. Os pools de identidades também suportam convidados não autenticados com funções restritas.

Uma API REST do API Gateway pode usar um **autorizador do Cognito**, que valida os tokens do pool de usuários sem nenhum código. Um **autorizador Lambda** executa lógica personalizada para tokens de outros sistemas. A autorização do IAM (SigV4) se adapta a chamadas entre serviços. Chaves de API e planos de uso servem para medição e limitação de taxa, e não são um mecanismo de autenticação.

### Outras proteções para aplicações

Use o **AWS Firewall Manager** para implantar políticas de WAF, Shield Advanced e grupos de segurança em todas as contas de uma organização. O **AWS Network Firewall** acrescenta inspeção com estado e filtragem por domínio dentro de uma VPC. O **ACM** fornece os certificados TLS. O **Amazon Route 53** resiste a ataques na camada DNS e suporta registros de alias para endpoints protegidos.

## Como funciona na prática

Passos para reforçar o site de ingressos:

1. Coloque uma distribuição do CloudFront na frente do ALB. Aponte o DNS (um registro de alias) para a distribuição.
2. Deixe o ALB acessível somente pelo CloudFront: permita a lista de prefixos gerenciada do CloudFront no grupo de segurança dele e adicione uma verificação de cabeçalho personalizado.
3. Crie uma ACL web global anexada à distribuição, com o conjunto de regras principal gerenciado pela AWS, o grupo de regras de banco SQL e a lista de reputação de IP.
4. Adicione uma regra baseada em taxa que limite cada IP a 500 requisições em cinco minutos no caminho `/login`. Use Count primeiro e revise as requisições de amostra.
5. Ative o log do WAF para o Amazon Data Firehose ou para o S3 e revise as requisições bloqueadas.
6. Mova o login para um pool de usuários do Cognito com MFA ativado. Adicione um autorizador do Cognito às rotas do API Gateway.
7. Assine o Shield Advanced para os recursos críticos se o negócio precisar da equipe de resposta e da proteção de custos.

Um trecho de uma regra baseada em taxa em JSON do WAFv2:

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## Armadilhas comuns

- **Esperar que um grupo de segurança pare SQL injection.** Grupos de segurança atuam nas camadas 3 e 4. Use o WAF para o conteúdo das aplicações.
- **Deixar a origem pública.** Se atacantes encontram o endereço do ALB ou do bucket, eles contornam o CloudFront e o WAF. Feche a origem.
- **Bloquear antes de testar.** Uma regra nova em modo Block pode impedir usuários legítimos. Execute-a primeiro em Count.
- **Confundir pools de usuários com pools de identidades.** Pools de usuários autenticam. Pools de identidades autorizam com credenciais da AWS.
- **Tratar chaves de API como segurança.** Elas identificam clientes para limitação de taxa. Use autorizadores para controle de acesso.
- **Ignorar a região da ACL web.** Uma ACL web para o CloudFront é criada no escopo global, e uma ACL para um ALB fica na mesma Região do ALB.

## Foco do exame

- Associe a ameaça (DDoS, injeção, bots) ao Shield, ao WAF, ao CloudFront ou à limitação de taxa.
- Distinga o Shield Standard do Shield Advanced.
- Escolha pools de usuários do Cognito para login e pools de identidades para credenciais temporárias da AWS.
- Escolha o método de autorização de API certo para usuários, tokens personalizados e serviços.
- Proteja as origens com OAC ou listas de prefixos, para que a borda não possa ser contornada.

## Resumo

- O Shield Standard é automático. O Shield Advanced acrescenta equipe de resposta, proteção de custos e detecção mais rica.
- O WAF filtra a camada 7 com regras gerenciadas, regras baseadas em taxa e regras personalizadas em uma ACL web.
- O CloudFront absorve o tráfego e oculta as origens, e o OAC mantém o S3 privado.
- Pools de usuários do Cognito cuidam do login dos clientes. Pools de identidades fornecem credenciais temporárias da AWS.
- O API Gateway oferece autorizadores do Cognito, Lambda e IAM.
- O Firewall Manager aplica proteções em toda a organização.
