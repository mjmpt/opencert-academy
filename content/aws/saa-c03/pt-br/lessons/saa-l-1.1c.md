---
id: saa-l-1.1c
exam: saa-c03
lang: pt-br
title: "Segurança multiconta: Organizations, SCPs, Control Tower, Identity Center e federação"
summary: "Projete uma estratégia de segurança para muitas contas da AWS com Organizations, políticas de controle de serviço, Control Tower, IAM Identity Center e federação com diretórios."
---

## Cenário

Uma fintech passou de 3 para 40 contas da AWS em dois anos. Cada conta tem os próprios usuários do IAM. Algumas equipes desligaram o CloudTrail para economizar, uma conta roda em uma Região não aprovada, e a equipe de auditoria não consegue obter uma lista de quem tem acesso a quê. O CISO pede uma estrutura em que novas contas já venham com salvaguardas configuradas, a equipe entre com um único login e certas ações fiquem bloqueadas para todos, inclusive para os administradores das contas.

## O que você precisa saber

### Por que usar várias contas

Uma conta da AWS é a fronteira de isolamento mais forte para permissões, cotas, cobrança e raio de impacto. As empresas dividem contas por ambiente (produção, testes), por carga de trabalho, por equipe e por função (segurança, registros, serviços compartilhados). Um comprometimento ou um erro em uma conta não se espalha para outra. O custo é a sobrecarga de gestão, que o AWS Organizations, o Control Tower e o IAM Identity Center foram criados para reduzir.

### AWS Organizations

O AWS Organizations permite criar ou convidar contas para dentro de uma **organização**, com uma **conta de gerenciamento** no topo. As contas ficam em **unidades organizacionais (UOs)**, que podem ser aninhadas. Você anexa políticas à raiz, a uma UO ou a uma conta, e as políticas são herdadas de cima para baixo. O Organizations também oferece faturamento consolidado, de modo que uma conta pagadora recebe a fatura combinada e os descontos por volume se aplicam entre as contas. O Organizations suporta vários tipos de política, entre elas políticas de controle de serviço, políticas de tags, políticas de backup e políticas de opt-out de serviços de IA.

Um layout comum tem UOs como Security, Infrastructure, Workloads (com Prod e NonProd abaixo), Sandbox e Suspended. A conta de gerenciamento não deve hospedar cargas de trabalho. Mantenha-a para faturamento e administração da organização.

### Políticas de controle de serviço

Uma SCP é uma salvaguarda sobre o número máximo de permissões disponíveis para os usuários e funções do IAM nas contas-membro. Propriedades importantes:

- As SCPs nunca concedem permissões. Uma identidade precisa de um allow nas próprias políticas e de nenhum bloqueio pela SCP.
- As SCPs se aplicam a todos os principais da conta-membro, inclusive ao usuário root da conta. Elas não se aplicam à conta de gerenciamento.
- Elas não afetam funções vinculadas a serviço.
- As permissões efetivas são a interseção das SCPs em cada nível, da raiz até a conta.
- Existem duas estratégias comuns. A **lista de negação** (deny list) mantém a política padrão `FullAWSAccess` e acrescenta negações explícitas. A **lista de permissão** (allow list) remove o `FullAWSAccess` e lista apenas os serviços permitidos. Listas de negação são mais simples de manter.

Usos típicos de SCPs: impedir sair da organização, impedir a desativação do CloudTrail, do GuardDuty ou do Config, restringir Regiões com `aws:RequestedRegion`, exigir criptografia e impedir a criação de usuários do IAM com chaves de acesso.

### AWS Control Tower

O Control Tower configura e governa um ambiente com várias contas, chamado **landing zone**, usando blueprints de boas práticas. Ele cria a estrutura de UOs, uma conta de arquivamento de logs e uma conta de auditoria, ativa o CloudTrail e o Config em todas as contas e configura o IAM Identity Center. Os **controles** (antes chamados de guardrails) são preventivos (implementados como SCPs ou como políticas de controle de recursos), detectivos (implementados com regras do AWS Config) ou proativos (hooks do CloudFormation). O **Account Factory** provisiona novas contas que seguem a linha de base. Escolha o Control Tower quando quiser uma linha de base governada sem construí-la por conta própria, e o Organizations sozinho quando precisar de uma estrutura personalizada e for gerenciar a linha de base em código.

### IAM Identity Center

O IAM Identity Center é a forma recomendada de dar à força de trabalho acesso de login único às contas e aplicações da AWS. Ele funciona sobre o Organizations. Você conecta uma fonte de identidades: o diretório integrado do Identity Center, o Active Directory (por meio do AWS Managed Microsoft AD ou de um AD Connector) ou um provedor de identidade externo que fale SAML 2.0 com provisionamento SCIM. Depois, você cria **conjuntos de permissões** (permission sets), que são modelos de políticas, e atribui usuários ou grupos a contas com um conjunto de permissões. O Identity Center cria uma função em cada conta de destino, e os usuários recebem credenciais de curta duração pelo portal de acesso ou pela CLI (`aws sso login`).

### Federação e serviços de diretório

Use federação quando as identidades já estiverem em um diretório corporativo. Dois caminhos:

| Necessidade | Escolha |
|---|---|
| Acesso da força de trabalho a muitas contas e aplicações | IAM Identity Center com o IdP corporativo ou o AD |
| Uma conta, um IdP SAML existente, sem Identity Center | Provedor de identidade SAML do IAM e uma função por grupo |
| Cargas de trabalho Windows precisam de Active Directory na AWS | AWS Managed Microsoft AD, com uma relação de confiança com o AD local, se necessário |
| Encaminhar logins para um AD local existente sem copiar dados | AD Connector |
| Clientes da sua aplicação fazem login | Amazon Cognito (um problema diferente do acesso da força de trabalho) |

### Compartilhamento de recursos entre contas

O AWS Resource Access Manager (RAM) compartilha recursos como sub-redes de VPC, anexos do Transit Gateway, regras do Route 53 Resolver e configurações do License Manager com outras contas ou UOs, sem copiá-los. O compartilhamento dentro da organização pode ser ativado uma vez, e não são necessários convites. Uma conta de serviços compartilhados é dona de uma VPC e compartilha as sub-redes dela com as contas de carga de trabalho, de modo que cada equipe lança recursos em sub-redes que não são suas.

## Como funciona na prática

Exemplo de SCP que bloqueia ações fora de duas Regiões aprovadas, com exceções para serviços globais, e protege os serviços de segurança contra desativação. Ela é anexada à UO Workloads.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

Etapas de implantação:

1. Ative o Control Tower na conta de gerenciamento e escolha a Região principal e as Regiões governadas.
2. Mova as contas existentes para as novas UOs (inscrevendo-as), para que recebam a linha de base.
3. Conecte o provedor de identidade corporativo ao IAM Identity Center e ative o SCIM para que os grupos sejam sincronizados.
4. Crie conjuntos de permissões (ReadOnly, Developer, Admin) e atribua os grupos às contas.
5. Anexe a SCP à UO Workloads somente depois de testá-la em uma UO Sandbox. Uma SCP errada pode trancar uma conta inteira.
6. Exclua os usuários antigos do IAM somente depois de confirmar o acesso por SSO.

## Armadilhas comuns

- **Esperar que uma SCP conceda acesso.** Ela apenas limita. Sem um allow no IAM, nada funciona.
- **Anexar uma SCP rigorosa na raiz logo de início.** Teste em uma UO sandbox. Uma negação mal feita bloqueia tudo abaixo dela.
- **Esquecer que as SCPs não se aplicam à conta de gerenciamento.** Mantenha as cargas de trabalho fora dela.
- **Usar usuários do IAM em cada conta em vez do Identity Center.** Isso multiplica as credenciais e o trabalho de auditoria.
- **Confundir o Cognito com o Identity Center.** O Cognito serve aos clientes da sua aplicação, e o Identity Center serve à força de trabalho.
- **SCP com lista de permissão e poucos serviços.** Ela quebra novos serviços sem aviso. Prefira listas de negação, a menos que o regime de conformidade exija uma lista de permissão.

## Foco do exame

- Recomende o Organizations com UOs e SCPs para salvaguardas em toda a organização.
- Escolha o Control Tower para uma landing zone governada e o Account Factory para novas contas.
- Escolha o IAM Identity Center para SSO da força de trabalho e a opção de diretório certa (Managed AD, AD Connector, IdP externo).
- Preveja as permissões efetivas como a interseção das políticas do IAM e das SCPs.
- Selecione o RAM para compartilhar recursos como sub-redes sem copiá-los.

## Resumo

- Muitas contas dão isolamento. O Organizations acrescenta estrutura, faturamento consolidado e políticas.
- As SCPs limitam as permissões de todos os principais das contas-membro, inclusive o root, mas nunca concedem.
- O Control Tower constrói e governa uma landing zone com controles preventivos, detectivos e proativos.
- O IAM Identity Center oferece SSO da força de trabalho com conjuntos de permissões entre contas.
- Escolha a opção de diretório que corresponde ao sistema de identidade existente.
- O RAM compartilha recursos entre contas sem duplicá-los.
