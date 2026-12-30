---
id: oci-l-4.2b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Network sources da OCI: CIDRs de IP público, listas de origem de VCN e políticas baseadas em IP"
summary: "Como as network sources da OCI combinam CIDRs IPv4 públicos e intervalos de IP privados de VCN para restringir permissões de política de IAM e acesso de login usando request.networkSource.name."
---

:::brief Ticket de contenção de chave de API roubada
Um desenvolvedor enviou acidentalmente um arquivo de configuração do OCI CLI com uma API signing key em um ticket de fabricante terceiro. Embora a equipe de segurança tenha alternado a chave imediatamente, o CISO deseja um controle preventivo para que, mesmo que as credenciais de um administrador de produção sejam roubadas no futuro, as chamadas de API da OCI para compartimentos de produção tenham sucesso apenas quando originadas dos IPs de saída da VPN corporativa ou da sub-rede privada de administração dentro da VCN de operações compartilhada.
:::

## O que as network sources da OCI fazem

Uma **network source** (origem de rede) da OCI é um recurso global de IAM (criado na sua home region) que define uma lista permitida de endereços IP dos quais as solicitações podem se originar. Uma única network source pode conter dois tipos de entradas:

1. **Endereços IP públicos ou blocos CIDR**: Endereços IPv4 ou intervalos de escritórios corporativos, gateways de VPN, gateways NAT ou jump hosts na internet pública (por exemplo, `198.51.100.16/28`).
2. **Origens de Virtual Cloud Network (VCN)**: OCIDs específicos de VCN da OCI emparelhados com um ou mais endereços IPv4 privados ou blocos CIDR privados dentro dessa VCN (por exemplo, VCN `ocid1.vcn.oc1.iad.aaaa...` com CIDR `10.20.4.0/24`).

Assim como a criação de um grupo dinâmico, **criar uma network source não bloqueia nem restringe nada por si só**. Uma network source só entra em vigor quando você a referencia dentro de uma condição `where` de política de IAM (usando `request.networkSource.name`) ou a anexa a uma política de login de domínio de identidade.

## CIDRs de IP público versus entradas de IP privado de VCN

Entender como a OCI enxerga o IP de origem de uma solicitação de API evita a interrupção mais comum em network sources. Quando uma instância Compute dentro de uma sub-rede privada chama um serviço da OCI, como Object Storage, IAM ou Vault, seu IP de origem aparente depende do caminho de roteamento da VCN:

| Caminho do tráfego até a API da OCI | O que o OCI IAM avalia como origem | Entrada de network source necessária |
|---|---|---|
| Estação de trabalho corporativa via VPN corporativa | Endereço IPv4 ou CIDR público de saída da VPN | CIDR de IP público (`198.51.100.16/28`) |
| VM em sub-rede privada via **NAT Gateway** | IP público reservado do NAT Gateway | IP público `/32` (`203.0.113.45/32`) |
| VM em sub-rede privada via **Service Gateway** | OCID da VCN de origem mais o IP privado da VM | OCID da VCN + CIDR da sub-rede privada (`10.20.4.0/24`) |
| VM em sub-rede pública com IP público efêmero/reservado | Endereço IPv4 público da instância | IP público `/32` (prefira Service Gateway + origem VCN em vez disso) |

Preste muita atenção à linha do **Service Gateway**. O tráfego roteado por um Service Gateway permanece na malha de rede interna da Oracle e nunca adquire um endereço IP público. Se você adicionar apenas o IP público do seu NAT Gateway a uma network source e depois rotear chamadas do Object Storage por um Service Gateway, toda solicitação dessa VM falhará na autorização até que você adicione o OCID da VCN e o CIDR da sub-rede privada à network source.

:::predict Preveja antes de conferir: uma VM de aplicativo na sub-rede privada `10.20.4.0/24` lê segredos do OCI Vault via um Service Gateway. Você cria uma network source `OpsPerimeter` contendo apenas o CIDR público do seu escritório corporativo `198.51.100.0/24` e anexa `Allow dynamic-group app-dg to read secret-family in compartment Prod where request.networkSource.name='OpsPerimeter'`. O que acontece quando a VM busca um segredo?
A solicitação é negada. O tráfego através do Service Gateway carrega o OCID da VCN da VM e o IP privado `10.20.4.x`, não o CIDR público corporativo. Você deve adicionar o OCID da VCN e `10.20.4.0/24` a `OpsPerimeter` (ou criar uma network source de VCN separada para cargas de trabalho).
:::

## Impondo restrições de IP em condições de política de IAM

Para vincular uma política de IAM a uma network source, adicione `request.networkSource.name` na cláusula `where` de uma instrução `Allow`. Você pode exigir uma única network source, permitir qualquer uma dentre várias network sources com `in (...)` ou combinar verificações de network source com outras condições usando `all { ... }`:

```text
# Permitir que ProdAdmins gerenciem Prod apenas a partir da network source CorpAndBastion
Allow group ProdAdmins to manage all-resources in compartment Prod where request.networkSource.name = 'CorpAndBastion'

# Permitir CorpAndBastion ou BackupVCN para operações de Object Storage
Allow group StorageOps to manage object-family in compartment Backups where request.networkSource.name in ('CorpAndBastion', 'BackupVCN')

# Exigir AMBAS as condições: network source E compartimento/região de destino
Allow group DbAdmins to manage autonomous-database-family in compartment Finance where all {request.networkSource.name = 'CorpAndBastion', request.region = 'us-ashburn-1'}
```

Como o OCI IAM avalia políticas **aditivamente** e não tem instrução `Deny`, uma condição de network source restringe apenas a instrução `Allow` em que aparece. Se um usuário pertencer tanto a `ProdAdmins` (restrito por `where request.networkSource.name = 'CorpAndBastion'`) quanto ao grupo padrão `Administrators` (`Allow group Administrators to manage all-resources in tenancy`, que não tem cláusula `where`), esse usuário ainda poderá gerenciar `Prod` a partir de qualquer IP público na internet.

Para impor um perímetro de IP rigoroso para administradores, você deve remover os administradores humanos de qualquer grupo `Allow` irrestrito (colocando-os apenas em grupos cujas políticas contenham `where request.networkSource.name = ...`) ou configurar uma **política de login** no domínio de identidade para bloquear logins no Console/SSO fora do perímetro de rede permitido. Lembre-se de que as políticas de login governam sessões interativas de Console/IdP, enquanto as condições `where request.networkSource.name` de política de IAM governam todas as ações de API da OCI, CLI, SDK e Console, incluindo solicitações autenticadas com API signing keys.

## Criando e anexando uma network source com o OCI CLI

As network sources são gerenciadas no root compartment da tenancy a partir da home region usando `oci iam network-source`. Abaixo está o fluxo de trabalho completo para definir uma network source híbrida combinando CIDRs públicos de VPN corporativa e uma sub-rede privada de gerenciamento dentro de uma VCN de operações e, em seguida, anexar uma política condicional:

```bash
# 1. Criar a network source na raiz da tenancy (home region)
oci iam network-source create \
  --compartment-id "$TENANCY_OCID" \
  --name "CorpAndBastion" \
  --description "Corporate VPN egress IPs and Ops VCN bastion subnet" \
  --public-source-list '["198.51.100.16/28"]' \
  --virtual-source-list "[{\"vcnId\": \"$OPS_VCN_OCID\", \"ipRanges\": [\"10.20.4.0/24\"]}]"

# 2. Verificar as entradas da network source criada
oci iam network-source list \
  --compartment-id "$TENANCY_OCID" \
  --output table

# 3. Criar uma política de IAM exigindo CorpAndBastion para ProdAdmins
oci iam policy create \
  --compartment-id "$TENANCY_OCID" \
  --name "ProdAdmins-IP-Restricted" \
  --description "Restrict ProdAdmins management to CorpAndBastion network source" \
  --statements '["Allow group ProdAdmins to manage all-resources in compartment Prod where request.networkSource.name='\''CorpAndBastion'\''"]'
```

Antes de aplicar uma restrição de network source a grupos administrativos em toda a tenancy, sempre teste a política em um grupo não crítico ou mantenha um procedimento de recuperação de emergência (break-glass) documentado no seu domínio de identidade para que uma queda de VPN ou mudança de IP não bloqueie todos os administradores.

:::warning Armadilhas de network source que interrompem o acesso ou contornam controles
- **Deixar o usuário em um grupo irrestrito**: Adicionar `where request.networkSource.name = ...` a uma política não substitui outra instrução `Allow` irrestrita (como `Administrators`) concedida ao mesmo usuário.
- **Confundir VCN Security Lists com IAM Network Sources**: Security Lists e Network Security Groups (NSGs) filtram **pacotes de rede** que entram ou saem de VNICs dentro de uma VCN. IAM Network Sources filtram **chamadas de API de serviço e plano de controle da OCI** com base no IP do chamador ou na origem da VCN.
- **Esquecer entradas de VCN do Service Gateway**: Instâncias privadas que alcançam serviços da OCI via Service Gateway não usam um IP público; inclua o OCID da VCN e o CIDR privado em `--virtual-source-list`.
- **Usar um nome de network source com erros de digitação**: A criação da política de IAM valida nomes de compartimento, mas verifique com cuidado a grafia exata do nome da network source em `request.networkSource.name` para que as solicitações não falhem silenciosamente.
:::

:::exam-lens Foco da prova: network sources e políticas condicionais (oci-4.2)
Para `oci-4.2`, lembre-se destes cenários de prova: (1) use uma **IAM network source** (`request.networkSource.name`) para restringir acesso de API/CLI/Console por CIDRs de IP público corporativo ou CIDRs privados de VCN, em vez de VCN Security Lists/NSGs (que controlam tráfego de pacotes de sub-rede/VNIC); (2) o tráfego de uma sub-rede privada por meio de um **Service Gateway** exige o **OCID da VCN + intervalo de IP privado** na network source; e (3) como as políticas da OCI são aditivas, um usuário que ainda pertence a um grupo `Allow` irrestrito contorna uma restrição condicional em outro grupo.
:::
