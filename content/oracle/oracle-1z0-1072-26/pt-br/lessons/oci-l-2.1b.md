---
id: oci-l-2.1b
exam: oracle-1z0-1072-26
lang: pt-br
title: "IPs privados, IPs públicos efêmeros e reservados, e VNICs"
summary: "Gerencie IPs privados primários e secundários, escolha entre endereços IP públicos efêmeros e reservados, anexe VNICs secundárias e configure verificações de origem e destino."
---

:::brief Failover da API de pagamentos e roteamento de appliance
Uma equipe de operações fintech executa duas instâncias de faturamento ativo-passivo em uma subnet pública e um appliance de firewall virtual inline em uma VCN hub. Parceiros colocam em allowlist um único IP público estático para a API de faturamento, de modo que reconstruir a instância primária nunca deve alterar esse endereço IP. Enquanto isso, o firewall virtual descarta pacotes encaminhados entre VCNs spoke porque a OCI descarta tráfego cujos endereços IP não correspondem à VNIC do firewall. Resolver ambos os chamados exige dominar IPs privados da OCI, ciclos de vida de IP público, VNICs secundárias e a flag de verificação de origem/destino.
:::

## Endereços IP privados primários e secundários

Cada **Virtual Network Interface Card (VNIC)** anexada a uma instância do OCI Compute recebe um **endereço IPv4 privado primário** de sua subnet no momento da criação. Esse IP privado primário permanece vinculado à VNIC durante todo o ciclo de vida da VNIC e não pode ser removido nem movido para outra VNIC.

Você também pode atribuir até 31 **endereços IP privados secundários** (total de 32 IPs privados por VNIC, sujeito aos limites do shape) a partir do mesmo CIDR da subnet. Diferentemente dos IPs privados primários, um IP privado secundário é independente do ciclo de vida de uma única VNIC e pode ser **desatribuído e reatribuído** para outra VNIC dentro da mesma subnet.

Essa capacidade de reatribuição sustenta padrões de alta disponibilidade, como o failover de IP virtual (VIP):

- **Nós de banco de dados ou API ativo-passivo**: configure o VIP da aplicação como um IP privado secundário no Nó A.
- **Gatilho de monitor de integridade**: se o Nó A falhar, um script de cluster ou uma chamada de OCI CLI reatribui o IP privado secundário para a VNIC do Nó B na mesma subnet sem alterar configurações de DNS ou de clientes.
- **Vinculação no nível do sistema operacional**: após adicionar um IP privado secundário na OCI, você também deve configurar o sistema operacional dentro da VM convidada para reconhecer o IP secundário em sua interface de rede.

## Endereços IP públicos efêmeros vs reservados

Um endereço IP público é um endereço IPv4 acessível pela internet e mapeado via NAT 1:1 para um endereço IP privado dentro de uma subnet pública. A OCI nunca atribui um IP público diretamente dentro do sistema operacional convidado; a malha de rede da VCN executa a tradução entre o IP público e o IP privado da VNIC. A OCI fornece dois tipos de IP público com ciclos de vida distintos.

| Atributo | IP público efêmero | IP público reservado |
|---|---|---|
| Ciclo de vida | Vinculado ao ciclo de vida da instância/VNIC; excluído ao desatribuir ou encerrar a instância | Persistente após o encerramento da instância; permanece na sua tenancy até que você o exclua |
| IP privado elegível | Apenas IP privado primário | IP privado primário ou secundário |
| Reatribuição | Não pode ser movido para outra VNIC ou IP privado | Pode ser movido entre IPs privados, VNICs ou instâncias na mesma região |
| Casos de uso típicos | Bastion hosts de curta duração, instâncias temporárias de desenvolvimento, clientes de saída sem allowlist | APIs em allowlist de parceiros, failover de VIP ativo-passivo, NAT Gateways, Load Balancers |
| Pool de criação | Pool de IPs públicos pertencente à Oracle | Pool da Oracle ou pool Bring Your Own IP (BYOIP) |

Observe a regra crucial que liga IPs privados e públicos: **um IP público efêmero só pode ser atribuído a um IP privado primário**, enquanto **um IP público reservado pode ser atribuído tanto a um IP privado primário quanto a um secundário**. Quando parceiros colocam em allowlist um endpoint estático para sua API de faturamento, crie um **IP público reservado** e associe-o a um IP privado secundário (ou IP privado primário) para poder migrá-lo de forma limpa durante atualizações de instância ou failover sem alterar o endereço IP externo.

:::warning Encerrar uma instância com IP público efêmero perde o endereço
Se uma instância usar um IP público efêmero e você encerrar a instância ou desatribuir o IP, a OCI libera imediatamente o endereço de volta para o pool público e você não poderá recuperar exatamente aquele IP. Converta endpoints críticos para IPs públicos reservados antes que clientes externos dependam deles.
:::

## VNICs primárias e secundárias

Uma instância Compute sempre inicia com uma **VNIC primária** anexada a uma subnet no Availability Domain da instância. A VNIC primária não pode ser desanexada. Dependendo do shape Compute (com limites máximos de VNIC e largura de banda dependentes do shape), você pode anexar **VNICs secundárias** a uma instância em execução ou parada.

As principais restrições arquiteturais para VNICs secundárias incluem:

- **Mesmo Availability Domain**: toda VNIC secundária anexada a uma instância deve estar no mesmo Availability Domain da instância (embora a subnet em si geralmente seja regional, qualquer VCN/subnet usada precisa ser acessível nesse AD).
- **Subnets ou VCNs diferentes**: uma VNIC secundária pode residir em uma subnet diferente da mesma VCN ou até mesmo em uma **VCN diferente** dentro da mesma região, permitindo uma interface de plano de gerenciamento em uma VCN e uma interface de plano de dados em outra.
- **Segurança e roteamento independentes**: cada VNIC possui seus próprios IPs privados, IP público opcional (se estiver em uma subnet pública) e suas próprias associações a Network Security Groups (NSGs).
- **Configuração no sistema operacional convidado**: anexar uma VNIC secundária cria uma nova NIC virtual dentro da instância, portanto você deve configurar a política de roteamento do sistema operacional convidado (por exemplo, scripts de interface de rede secundária ou roteamento baseado em política de origem) para evitar roteamento assimétrico entre duas interfaces no mesmo host.

:::predict Um administrador anexa uma VNIC secundária de `vcn-mgmt` (`10.30.1.0/24`) a uma instância cuja VNIC primária está em `vcn-app` (`10.20.1.0/24`). O administrador pode mover a VNIC primária para `vcn-mgmt` em vez disso?
Não. A VNIC primária está permanentemente vinculada à instância e à sua subnet original durante todo o ciclo de vida da instância. Apenas VNICs secundárias podem ser desanexadas ou anexadas a diferentes subnets ou VCNs após a inicialização.
:::

## Verificação de origem e destino nas VNICs

Por padrão, toda VNIC da OCI possui a **verificação de origem/destino habilitada** (`skipSourceDestCheck: false`). Quando habilitada, a OCI valida que o IP de origem de cada pacote de saída que deixa a VNIC e o IP de destino de cada pacote de entrada que chega à VNIC correspondam a um dos IPs privados atribuídos àquela VNIC.

Esse padrão protege contra IP spoofing, mas interrompe instâncias que atuam como appliances de rede:

- **Firewalls virtuais e appliances IDS/IPS** inspecionando ou encaminhando tráfego entre subnets ou VCNs.
- **Instâncias NAT personalizadas ou roteadores em software** encaminhando pacotes cujo IP de origem ou destino pertence a subnets remotas em vez da própria VNIC do appliance.

Para permitir que uma instância encaminhe pacotes de outros endereços IP, defina **Skip Source/Destination Check** como `true` nas VNICs relevantes. Sem essa configuração, o firewall recebe ou encaminha pacotes cujos cabeçalhos referenciam subnets externas, e o hypervisor da OCI os descarta silenciosamente.

## Gerenciando IPs e VNICs com a OCI CLI

Use os comandos `oci network` e `oci compute` para criar IPs públicos reservados, reatribuir IPs privados secundários durante failover e desabilitar verificações de origem/destino em appliances virtuais.

```bash
# Criar um IP público reservado persistente no compartimento
oci network public-ip create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --lifetime RESERVED \
  --display-name billing-api-reserved-ip

# Adicionar um IP privado secundário reatribuível a uma VNIC existente
oci network private-ip create \
  --vnic-id ocid1.vnic.oc1.iad.examplevnicA \
  --display-name billing-vip \
  --ip-address 10.20.4.25

# Reatribuir esse IP privado secundário para a VNIC B de reserva durante failover
oci network private-ip update \
  --private-ip-id ocid1.privateip.oc1.iad.exampleprivip \
  --vnic-id ocid1.vnic.oc1.iad.examplevnicB

# Associar o IP público reservado ao IP privado do VIP
oci network public-ip update \
  --public-ip-id ocid1.publicip.oc1.iad.examplepubip \
  --private-ip-id ocid1.privateip.oc1.iad.exampleprivip

# Desabilitar a verificação de origem/destino na VNIC de um appliance firewall
oci network vnic update \
  --vnic-id ocid1.vnic.oc1.iad.examplefwvnic \
  --skip-source-dest-check true
```

Quando você reatribui um IP privado secundário que já carrega um IP público reservado da VNIC A para a VNIC B na mesma subnet, o IP público reservado se move automaticamente junto com esse IP privado secundário. Verifique o estado do anexo em seguida com `oci network vnic get --vnic-id <ocid>`.

:::exam-lens O que o exame 1Z0-1072-26 cobra sobre IPs e VNICs
Distinga IPs públicos **efêmeros** (apenas IP privado primário, perdidos no encerramento) de IPs públicos **reservados** (persistentes, móveis entre VNICs, atribuíveis a IPs privados secundários). Saiba que **IPs privados secundários** permitem failover rápido de VIP dentro da mesma subnet, **VNICs secundárias** permitem multi-homing entre subnets ou VCNs no mesmo AD e **`skipSourceDestCheck: true`** é obrigatório sempre que uma instância roteia ou encaminha tráfego em nome de outros hosts.
:::
