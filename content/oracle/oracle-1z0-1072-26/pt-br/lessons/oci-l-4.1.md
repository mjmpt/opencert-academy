---
id: oci-l-4.1
exam: oracle-1z0-1072-26
lang: pt-br
title: "Arquitetura de OCI IAM: tenancies, regiões, domínios de identidade, usuários e grupos"
summary: "Como a Oracle Cloud Infrastructure organiza recursos globais de IAM na região inicial, separa populações de usuários com domínios de identidade e mapeia usuários federados, MFA e grupos para políticas."
---

:::brief Ticket de integração multirregião
Uma empresa de logística abre uma segunda região OCI em Frankfurt enquanto todos os administradores trabalham na região inicial de Ashburn. Ao mesmo tempo, uma firma de auditoria externa precisa de acesso temporário somente leitura por seis semanas sob regras rigorosas de MFA, sem misturar contas de terceiros no diretório interno da força de trabalho. Sua equipe precisa de uma estrutura de IAM que mantenha a federação corporativa intacta, isole identidades de parceiros e replique de forma limpa entre as regiões assinadas.
:::

## Limites da tenancy e replicação global de IAM

Todo ambiente Oracle Cloud Infrastructure (OCI) começa com uma **tenancy**, que é a conta raiz isolada criada quando sua organização se inscreve. Quando a tenancy é provisionada, a Oracle atribui uma **home region** (região inicial) e cria um **root compartment** (compartimento raiz) cujo Oracle Cloud Identifier (OCID) é idêntico ao OCID da tenancy. Um grupo padrão chamado `Administrators` também é criado no domínio de identidade padrão, com uma política padrão concedendo a esse grupo controle total sobre todos os recursos da tenancy.

Ao contrário de instâncias Compute ou Virtual Cloud Networks (VCNs), os recursos de IAM são **globais**. Você cria e edita domínios de identidade, usuários, grupos, compartimentos e políticas de IAM na **home region** da sua tenancy. A OCI replica automaticamente essas definições de IAM para todas as outras regiões às quais a tenancy está assinada. Se a home region sofrer uma interrupção no plano de controle, as cargas de trabalho em execução em regiões secundárias continuam autenticando com base nos dados de IAM em cache, embora não seja possível modificar políticas de IAM ou criar novos grupos até que o plano de controle da home region fique acessível novamente.

```text
Tenancy (OCID: ocid1.tenancy.oc1..aaaa...)
├── Home Region (us-ashburn-1)  <-- Alterações de IAM acontecem aqui
│   ├── Root Compartment (mesmo OCID da tenancy)
│   ├── Default Identity Domain (SSO corporativo + Admins)
│   └── Custom Identity Domain: Auditors (regras externas de MFA)
└── Região assinada (eu-frankfurt-1)  <-- Alterações de IAM replicam para cá
    └── Compute, VCN e Storage regionais governados pelo IAM replicado
```

Todo recurso da OCI recebe um **OCID** exclusivo no formato `ocid1.<RESOURCE_TYPE>.<REALM>.<REGION>.<UNIQUE_ID>`. Para objetos globais de IAM, como usuários, grupos, compartimentos e políticas, o campo `<REGION>` fica em branco (dois pontos consecutivos, como `ocid1.group.oc1..aaaa...`), porque o identificador abrange todas as regiões assinadas.

:::predict Preveja antes de conferir: a home region da sua tenancy é `us-ashburn-1`, e você assina `eu-frankfurt-1`. Você muda o seletor de região do Console para Frankfurt e tenta criar um novo grupo de IAM. O que acontece?
O Console solicita ou redireciona você para criar os recursos de IAM na home region (`us-ashburn-1`), ou uma chamada de API enviada diretamente para o endpoint de IAM de Frankfurt falha. Modificações de IAM devem ser direcionadas à home region e, em seguida, a OCI replica o novo grupo para Frankfurt.
:::

## Domínios de identidade do IAM: Default versus domínios personalizados

O OCI IAM moderno utiliza **identity domains** (domínios de identidade) como contêineres autônomos para usuários, grupos, grupos dinâmicos, provedores de identidade federados, políticas de login e configurações de autenticação multifator (MFA). Toda nova tenancy inclui um domínio de identidade **Default** colocado no root compartment. Se sua organização precisar apenas de um diretório para a força de trabalho, você pode manter todos os usuários internos, grupos e integrações de SSO nesse domínio Default.

Quando precisar de regras de autenticação separadas, políticas de senha, identidade visual ou limites administrativos para populações distintas, você cria **domínios de identidade adicionais (personalizados)**. Cada domínio personalizado reside dentro de um compartimento designado, permitindo delegar a administração do domínio a um administrador de compartimento sem dar a essa pessoa controle sobre o domínio Default ou sobre o grupo `Administrators` de toda a tenancy.

| Dimensão de design | Domínio de identidade Default | Domínio de identidade personalizado |
|---|---|---|
| Criação e posicionamento | Provisionado automaticamente no root compartment | Criado manualmente dentro de qualquer compartimento escolhido |
| Caso de uso principal | Administradores internos e SSO principal da força de trabalho | Parceiros externos, aplicativos de clientes ou identidades isoladas de dev/test |
| Autenticação e MFA | Compartilha um conjunto de políticas de login e senha | Políticas de login, regras de MFA e vínculos de IdP externo independentes |
| Delegação administrativa | Controlado por admins da tenancy ou do domínio raiz | Pode ser delegado a admins de domínio com escopo em um compartimento |
| Referência de grupo em políticas | `Allow group <GroupName> to ...` | `Allow group '<DomainName>'/'<GroupName>' to ...` |

A OCI oferece vários tipos de domínio de identidade (como Free, Oracle Apps, Oracle Apps Premium, Premium e External User) que fornecem diferentes níveis de gerenciamento de ciclo de vida, segurança adaptativa e limites de SSO para aplicativos. Consulte a documentação da OCI para ver os limites atuais dos tipos de domínio antes de escolher um tipo para aplicativos externos de clientes.

## Principais, usuários, grupos e tipos de credenciais

Um **principal** de IAM é qualquer entidade autorizada a interagir com recursos da OCI. A OCI reconhece três categorias de principais: **usuários de IAM** (contas humanas ou de serviço dentro de um domínio de identidade), **instance principals** (instâncias Compute autenticadas via grupos dinâmicos) e **resource principals** (serviços em nuvem como Functions ou notebooks de Data Science autenticados via grupos dinâmicos).

Para acesso humano, você cria **users** (usuários) dentro de um domínio de identidade e os coloca em **groups** (grupos). Uma regra crítica do OCI IAM é que **as políticas nunca concedem permissões diretamente a um usuário**. Toda instrução `Allow` de IAM nomeia um `group`, um `dynamic-group`, `any-user`, `any-group` ou um `service` da OCI. Um usuário adquire permissões estritamente por meio da associação a um ou mais grupos. Quando um terceirizado sai ou muda de equipe, removê-lo do grupo revoga imediatamente as permissões da política do grupo.

| Tipo de credencial | Caso de uso típico | Onde é configurada |
|---|---|---|
| Senha do Console | Login interativo na web no Console da OCI | Perfil do usuário no domínio de identidade (combinada com MFA) |
| API signing key | Par de chaves pública/privada RSA para OCI CLI, SDKs e chamadas REST | Configurações do usuário -> API Keys (máximo de 3 chaves por usuário) |
| Auth token | Segredo gerado pela Oracle para Swift, login Docker no OCIR e SMTP | Configurações do usuário -> Auth Tokens (máximo de 2 tokens por usuário) |
| Customer secret key | Par de access key e secret key para a API compatível com S3 | Configurações do usuário -> Customer Secret Keys (máximo de 2 por usuário) |
| Senha de banco de dados | Conexão direta com Autonomous Database ou ferramentas de OCI Database | Configurações do usuário -> Database Passwords |

Se um funcionário esquecer a senha do Console ou perder um dispositivo MFA, um administrador de domínio poderá redefinir a senha ou ignorar o MFA temporariamente na página Users do domínio de identidade. Nunca compartilhe uma única conta de usuário ou uma única API signing key RSA entre vários engenheiros, pois os logs do OCI Audit atribuem cada ação de API ao OCID do principal chamador.

## Federação e MFA dentro de um domínio de identidade

As empresas raramente mantêm um segundo conjunto de senhas dentro da OCI. Em vez disso, você configura a **federação de identidade** dentro do domínio de identidade relevante para que os funcionários entrem por meio de um provedor de identidade (IdP) corporativo existente, como Microsoft Entra ID, Okta ou Ping Identity, usando **SAML 2.0** ou **OpenID Connect (OIDC)**.

Durante a configuração da federação, você estabelece uma relação de confiança entre o IdP externo e o domínio de identidade da OCI e, em seguida, mapeia os grupos do IdP externo para grupos da OCI dentro desse domínio. Quando um usuário faz login via SSO, a OCI lê a asserção de grupo do token SAML ou OIDC e avalia todas as políticas de OCI IAM anexadas aos grupos da OCI mapeados. Para a firma de auditoria externa do ticket inicial, colocá-la em um domínio de identidade `Auditors` separado permite manter contas locais no domínio com imposição obrigatória de MFA por TOTP ou FIDO2, enquanto a equipe interna continua autenticando via federação SAML corporativa no domínio Default.

## Gerenciando domínios, usuários e grupos com o OCI CLI

Para inspecionar domínios de identidade e provisionar um grupo isolado `ExternalAuditors` a partir de uma estação de trabalho autorizada, direcione os comandos para sua home region e recupere primeiro a URL de endpoint do domínio. Comandos direcionados a um domínio de identidade usam o namespace `oci identity-domains` (que recebe a URL `--endpoint` do domínio) ou `oci iam` para descoberta de domínios no nível da tenancy.

```bash
# 1. Listar domínios de identidade no root compartment (executar na home region)
oci iam domain list --compartment-id "$TENANCY_OCID" \
  --query "data[].{Name:displayName,State:\"lifecycle-state\",URL:url}" \
  --output table

# 2. Criar um grupo dentro do endpoint do domínio de identidade de destino
oci identity-domains group create \
  --endpoint "$DOMAIN_URL" \
  --display-name "ExternalAuditors" \
  --schemas '["urn:ietf:params:scim:schemas:core:2.0:Group"]'

# 3. Verificar usuários no domínio antes de adicionar membros ao grupo
oci identity-domains users list \
  --endpoint "$DOMAIN_URL" \
  --query "data.resources[].{User:userName,ID:id,Active:active}" \
  --output table
```

Observe a distinção: `oci iam domain list` consulta o plano de controle da OCI para retornar o OCID e a URL SCIM `--endpoint` exclusiva de cada domínio, enquanto as operações `oci identity-domains` falam diretamente com o endpoint daquele domínio para gerenciar usuários, grupos e regras de login. Quando você escrever posteriormente uma política de IAM para `ExternalAuditors` dentro do domínio `Auditors`, deverá incluir o prefixo do domínio `'Auditors'/'ExternalAuditors'`.

:::warning Erros comuns com domínios e grupos de IAM
- **Esquecer o prefixo do domínio em políticas**: Escrever `Allow group ExternalAuditors to ...` procura apenas no domínio de identidade **Default**. Grupos em qualquer domínio não padrão devem ser escritos como `'DomainName'/'GroupName'`.
- **Deixar senhas locais habilitadas para administradores federados**: Se você configurar a federação SAML, mas não impuser MFA ou não desabilitar senhas locais desnecessárias na política de login do domínio, invasores que adivinharem uma senha local legada contornam as verificações de SSO corporativo.
- **Tentar escrever políticas por usuário**: A sintaxe de política da OCI rejeita nomes de usuário. Sempre coloque contas de serviço ou engenheiros individuais em um grupo dedicado, mesmo que o grupo tenha apenas um membro.
:::

:::exam-lens Foco da prova: fundamentos de IAM e domínios de identidade (oci-4.1)
Espere questões testando quatro pontos principais: (1) recursos de IAM são globais e gerenciados apenas na **home region**, replicando para todas as regiões assinadas; (2) **domínios de identidade** isolam populações de usuários, federação e políticas de MFA, e grupos de domínios não padrão exigem a sintaxe `'DomainName'/'GroupName'` nas políticas; (3) permissões se aplicam apenas a **groups** ou **dynamic groups**, nunca diretamente a usuários individuais; e (4) cada tipo de credencial atende a um protocolo distinto (API signing key para CLI/SDK, Auth token para OCIR/Swift, Customer secret key para compatibilidade com S3).
:::
