---
id: oci-l-1.2b
exam: oracle-1z0-1072-26
lang: pt-br
title: "Gerenciando imagens de computação, ofertas do Marketplace e migrações BYOI"
summary: "Selecione imagens de plataforma, Marketplace e personalizadas, configure importação e exportação Bring Your Own Image (BYOI) via Object Storage e escolha modos de inicialização paravirtualizado vs emulado."
---

:::brief Padronizando imagens golden e migrando VMs legadas
Uma equipe de operações de varejo gerencia dois fluxos distintos de sistema operacional. Para camadas web novas, os engenheiros querem imagens Oracle Linux atualizadas com agentes de monitoramento pré-instalados prontas para instance pools. Ao mesmo tempo, uma equipe de contabilidade precisa migrar via lift-and-shift um appliance Linux legado exportado de um hypervisor VMware local como arquivo VMDK sem reinstalar a pilha de aplicação do zero.
:::

## Imagens de plataforma, Marketplace e imagens personalizadas

A OCI oferece três formas nativas de obter um disco de inicialização de sistema operacional antes mesmo de considerar importações externas:

- **Platform images**: Mantidas e publicadas pela Oracle, incluindo Oracle Linux, Ubuntu, compilações Linux compatíveis com CentOS, Windows Server e imagens especializadas Oracle Linux Cloud Developer ou para GPU. A Oracle atualiza platform images regularmente com patches de segurança e versões atuais do Oracle Cloud Agent.
- **Imagens do Oracle Cloud Marketplace**: Appliances de parceiros terceiros (firewalls, load balancers, ferramentas de análise) e aplicações corporativas da Oracle empacotadas como imagens prontas para iniciar ou stacks Terraform. Listagens do Marketplace executam como **Bring Your Own License (BYOL)**, em que você aplica uma licença existente do fabricante, ou como listagens **pagas** faturadas pela OCI.
- **Custom images**: Criadas a partir da captura do disco de inicialização de uma instância OCI existente. Custom images servem como modelos golden para instance configurations e instance pools, reduzindo atrasos de provisionamento no boot causados por longas instalações de pacotes via cloud-init.

| Origem da imagem | Quem mantém o SO base | Caso de uso principal | Regra operacional principal |
|---|---|---|---|
| **Platform image** | Oracle | Ponto de partida padrão de SO | Atualizada regularmente; use a versão mais recente para novas implantações |
| **Imagem do Marketplace** | Oracle ou parceiro ISV | Appliances e softwares pré-empacotados | Verifique termos BYOL vs licença paga e shapes compatíveis |
| **Custom image** | Sua equipe de operações | Imagens golden para pools e builds repetíveis | Captura apenas o boot volume, não block volumes anexados |
| **BYOI (Imagem importada)** | Sua equipe de operações | Migração de VMs locais ou de outras nuvens | Preparada via Object Storage em formato QCOW2, VMDK ou OCI |

## Capturando e compartilhando imagens personalizadas

Quando você cria uma custom image a partir de uma instância OCI em execução, a OCI interrompe ou pausa brevemente as gravações em disco para capturar um snapshot consistente **apenas do boot volume**. Quaisquer block volumes secundários anexados à instância **não** são incluídos na custom image. Se uma aplicação armazena configuração ou binários em um volume de dados secundário, consolide-os no boot volume antes da captura ou faça backup e anexe os volumes de dados separadamente por meio de backups ou clones de Block Volume.

Custom images residem em uma **região** e um **compartimento** específicos. Para reutilizar uma custom image em outra região ou outra tenancy OCI, exporte a custom image para um bucket do **OCI Object Storage**, copie ou acesse o objeto na região ou tenancy de destino e importe-o de volta para o Compute como custom image. Exportar e importar via Object Storage usa o formato `.oci` ao mover entre ambientes OCI para que os metadados da OCI e as capacidades de inicialização viajem junto com a imagem de disco.

Ao escolher uma imagem base para cargas de produção, avalie com cuidado o licenciamento da imagem e os limites do ciclo de vida do sistema operacional:

- **Cadência de atualização das platform images**: A Oracle publica platform images atualizadas periodicamente com patches de segurança e versões recentes de agentes. Em vez de aplicar atualizações manualmente sobre custom images com um ano de idade, reconstrua custom images golden regularmente a partir da platform image mais recente por meio de um pipeline automatizado (como Packer).
- **Capacidades de custom image**: Toda custom image armazena compatibilidade de shapes e capacidades de inicialização (firmware BIOS vs UEFI, tipos de anexo de NIC e armazenamento paravirtualizado vs emulado, nomenclatura consistente de dispositivos e suporte a criptografia em trânsito). Editar as capacidades da imagem permite restringir ou expandir quais shapes podem iniciar a partir dessa custom image.
- **Stack do Marketplace vs imagem**: Algumas ofertas do Oracle Cloud Marketplace são implantadas como imagens de VM independentes semelhantes a custom images, enquanto outras são implantadas como stacks do **Resource Manager (Terraform)** que provisionam VCNs, load balancers e nós de computação juntos. Verifique se uma listagem do Marketplace exige aceitar termos do parceiro na tenancy de destino antes de automatizar implantações.

:::warning Aplicações multi-volume e imagens personalizadas
Nunca presuma que uma custom image preserva um servidor inteiro com múltiplos discos. Arquivos de banco de dados ou uploads da aplicação armazenados em `/mnt/data` em um block volume anexado estarão ausentes quando você iniciar uma instância a partir da custom image. Planeje backups de Block Volume ou scripts de automação para discos secundários.
:::

## Bring Your Own Image (BYOI) e modos de inicialização

O **Bring Your Own Image (BYOI)** permite importar imagens de disco de máquina virtual exportadas do VMware, KVM, Hyper-V ou outro provedor de nuvem para a OCI. Você envia o arquivo de disco para um bucket do OCI Object Storage e depois executa um trabalho de importação especificando o compartimento, o namespace do Object Storage, o bucket, o nome do objeto e o tipo de imagem de origem (`QCOW2`, `VMDK` ou `OCI`).

Escolher o **modo de inicialização** (launch mode) correto durante a importação determina a compatibilidade e o desempenho de I/O:

- **Modo Paravirtualized**: Usa drivers paravirtualizados (drivers de armazenamento e rede `virtio`) integrados em kernels Linux modernos (kernel 3.4 e posteriores) e drivers VirtIO do Windows. O modo Paravirtualized entrega throughput de disco e desempenho de rede muito maiores que hardware emulado e é **obrigatório** para shapes AMD, shapes Arm e imagens Windows importadas.
- **Modo Emulated**: Emula dispositivos físicos legados (boot BIOS, armazenamento IDE/SATA emulado e NICs Intel e1000 emuladas). O modo Emulated permite que sistemas operacionais mais antigos sem drivers `virtio` inicializem na OCI como primeiro passo de lift-and-shift, ao custo de menor throughput de I/O e compatibilidade mais restrita de shapes.
- **Modo Native**: Usado internamente para platform images otimizadas diretamente para o hardware da OCI.

Se você importar uma VM Linux legada em **modo emulated** apenas para colocá-la em funcionamento na OCI, não precisa deixá-la permanentemente com drivers emulados. Depois de inicializar a instância, instale os drivers KVM/paravirtualizados necessários dentro do sistema operacional convidado, capture uma nova custom image dessa instância, edite as **capacidades** da nova custom image para selecionar o modo de inicialização **Paravirtualized** e inicie instâncias substitutas usando a configuração paravirtualizada mais rápida.

:::predict Preveja antes de conferir: um administrador exporta uma máquina virtual RHEL 6 local como VMDK sem drivers VirtIO, envia para o Object Storage e a importa na OCI usando o modo de inicialização Paravirtualized. O que acontece quando a instância tenta inicializar?
A instância falha ao inicializar ou não consegue detectar seu disco raiz e sua interface de rede porque o kernel legado não possui os drivers paravirtualizados `virtio`. O administrador deve importá-la primeiro no modo **Emulated** (em um shape compatível), instalar os drivers paravirtualizados, capturar uma custom image e depois alterar as capacidades para o modo Paravirtualized.
:::

## Permissões IAM e comandos CLI de importação e exportação

Como a importação e a exportação de imagens transferem gigabytes de dados de disco pelo Object Storage, a OCI exige **políticas IAM** específicas além das permissões padrão de imagens do Compute:

- **Exportando uma imagem**: O serviço Compute (ou usuário) precisa de acesso de leitura à custom image e acesso de gravação/gerenciamento no bucket de destino do Object Storage.
- **Importando uma imagem**: O usuário ou serviço precisa de acesso de leitura ao objeto de origem no Object Storage (`read objects`) e permissão para criar custom images (`manage instance-images`) no compartimento de destino.

Use os comandos da OCI CLI abaixo para exportar uma custom image existente para o Object Storage ou importar uma imagem VMDK ou QCOW2 enviada pela sua equipe de migração:

```bash
# Exportar uma custom image para o Object Storage em formato OCI para transferência entre regiões
oci compute image export to-object \
  --image-id ocid1.image.oc1.phx.examplecustomimage \
  --namespace mytenancyns \
  --bucket-name image-transfers \
  --name app-golden-v2.oci \
  --export-format OCI

# Importar uma imagem VMDK enviada do Object Storage em modo Emulated
oci compute image import from-object \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --namespace mytenancyns \
  --bucket-name byoi-staging \
  --name legacy-accounting.vmdk \
  --display-name "legacy-accounting-emulated" \
  --source-image-type VMDK \
  --launch-mode EMULATED
```

Você também pode importar e exportar por meio de uma URL **Pre-Authenticated Request (PAR)** do Object Storage (`import from-object-uri` e `export to-object-uri`), o que evita conceder políticas IAM diretas entre tenancies no bucket ao transferir uma imagem entre tenancies separadas.

## Escolhendo o fluxo de imagem certo na prova

Para questões de `oci-1.2` envolvendo imagens, associe o requisito ao caminho suportado mais simples:

- Use **platform images** com cloud-init para compilações padrão de sistema operacional.
- Use **custom images** quando a instalação de software em tempo de boot for lenta demais para pools de autoscaling, lembrando que custom images capturam apenas o **boot volume**.
- Use o **Marketplace** para appliances pré-construídos de fabricantes (verificando modelos BYOL vs pagos).
- Use **BYOI** via Object Storage (`QCOW2`, `VMDK`, `OCI`) ao migrar VMs externas, selecionando o modo **Paravirtualized** sempre que os drivers `virtio` estiverem presentes no sistema operacional convidado e o modo **Emulated** apenas para sistemas legados até que os drivers sejam adicionados.
