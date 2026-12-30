---
id: oci-l-1.2c
exam: oracle-1z0-1072-26
lang: pt-br
title: "Operando instâncias com OS Management Hub, plugins do Cloud Agent e eventos de manutenção"
summary: "Gerencie plugins do Oracle Cloud Agent, aplique patches em frotas com OS Management Hub e lide com live migration e reboot migration durante eventos de manutenção de infraestrutura da OCI."
---

:::brief Acúmulo de patches e aviso próximo de manutenção de host
Uma equipe de operações de plataforma recebe dois alertas na mesma terça-feira. Auditores de segurança sinalizaram 40 instâncias Oracle Linux que perderam as atualizações de kernel do mês passado porque execuções manuais de `dnf` foram ignoradas, e a OCI publicou um aviso de manutenção de infraestrutura para um host físico executando duas VMs de banco de dados DenseIO com prazo em 14 dias. A equipe precisa de aplicação automatizada de patches de SO e de uma forma controlada para realocar as VMs de banco de dados durante uma janela aprovada no domingo.
:::

## Oracle Cloud Agent e gerenciamento de plugins

O **Oracle Cloud Agent** é um daemon leve de software pré-instalado em platform images da OCI (Oracle Linux, Ubuntu, Windows Server) que gerencia plugins no nível do host sem exigir acesso SSH de entrada. Pela aba **Oracle Cloud Agent** na página de detalhes da instância (ou pela OCI CLI e API), administradores habilitam, desabilitam e verificam o status de plugins individuais.

Plugins comuns do Oracle Cloud Agent incluem:

- **Compute Instance Monitoring**: Coleta métricas no nível do sistema operacional, como utilização de CPU, memória e disco, e as envia para o serviço OCI Monitoring.
- **OS Management Hub Agent**: Registra instâncias OCI Compute no **OS Management Hub** para executar aplicação agendada de patches, gerenciamento de fontes de software e consultas de pacotes.
- **Bastion**: Permite que o serviço OCI Bastion estabeleça sessões temporárias SSH ou de port-forwarding autorizadas por IAM para instâncias em sub-redes privadas.
- **Vulnerability Scanning**: Executa verificações de CVE baseadas em host e verificações de configuração para o serviço OCI Vulnerability Scanning.
- **Custom Logs Monitoring**: Transmite arquivos de log do host para o OCI Logging.

Cada plugin reporta um de quatro estados operacionais: **`RUNNING`**, **`STOPPED`**, **`NOT_SUPPORTED`** ou **`INVALID`**. Se um plugin reportar `NOT_SUPPORTED`, verifique se a versão do sistema operacional convidado ou a imagem suporta esse plugin. Se um plugin necessário como `OS Management Hub Agent` estiver `STOPPED`, verifique se o plugin está habilitado em `agent_config` da instância e se a sub-rede da instância ou o service gateway permite conectividade de saída para os endpoints de serviço da OCI.

Ao diagnosticar o Oracle Cloud Agent em um host Oracle Linux, administradores podem inspecionar o daemon local diretamente via `systemctl status oracle-cloud-agent` e revisar logs de plugins em `/var/log/oracle-cloud-agent/`. Tenha em mente que desabilitar um plugin em `agent_config` da instância impede que os serviços da OCI acessem esse recurso mesmo que o daemon esteja em execução localmente, enquanto habilitar o plugin **Bastion** permite que engenheiros removam jump hosts completamente e dependam de políticas IAM mais chaves efêmeras de sessão SSH.

## OS Management Hub (antigo OS Management)

O serviço legado **OS Management** da OCI chegou ao fim da vida útil em abril de 2025 e foi sucedido pelo **OS Management Hub**. Tanto o guia da prova quanto documentações mais antigas fazem referência a conceitos de OS Management, enquanto implantações atuais da OCI usam o **OS Management Hub** como o serviço centralizado de ciclo de vida de patches e pacotes.

O OS Management Hub permite que administradores gerenciem atualizações de software em três ambientes a partir de um único console:

1. **Instâncias OCI Compute**: Gerenciadas pelo plugin **OS Management Hub Agent** dentro do Oracle Cloud Agent (exige Oracle Cloud Agent versão 1.40 ou posterior). No Oracle Linux, o plugin usa permissões `sudo` para aplicar atualizações; em instâncias Windows, usa a conta de serviço virtual `OCAOSMH`.
2. **Hosts locais e em nuvens de terceiros**: Gerenciados por meio do **Management Agent Cloud Service (MACS)** com o plugin OS Management Hub habilitado, em vez do Oracle Cloud Agent.
3. **Frotas em sub-redes privadas**: Usam uma **Management Station** do OS Management Hub atuando como espelho local de repositório de software e proxy para que instâncias privadas não precisem de acesso direto à internet pública para baixar RPMs ou patches.

Com o OS Management Hub, você agrupa instâncias em **managed instance groups**, anexa **software sources** aprovadas (canais base de SO, erratas de segurança ou repositórios personalizados) e agenda trabalhos recorrentes de atualização com janelas de manutenção. Usando **lifecycle stages** (como `dev`, `test` e `prod`), você promove versões testadas de pacotes sequencialmente entre ambientes em vez de aplicar patches em produção imediatamente quando pacotes upstream são publicados.

Além de atualizações rotineiras de RPM ou Windows, o OS Management Hub permite que equipes de segurança auditem inventários de pacotes instalados entre compartimentos e verifiquem conformidade com patches de CVE sem executar loops SSH manuais. Quando um perfil autônomo ou agendado é anexado a um compartimento, instâncias recém-iniciadas registram-se automaticamente no lifecycle stage atribuído e recebem atualizações aprovadas na próxima janela de manutenção.

:::warning Falta de grupo dinâmico IAM ou acesso ao serviço
Instalar ou habilitar o plugin OS Management Hub em uma instância não basta por si só. As instâncias também precisam pertencer a um **grupo dinâmico** IAM com permissão concedida para se comunicar com o OS Management Hub, e instâncias privadas precisam de alcançabilidade de rede para os endpoints de serviço da OCI ou para uma Management Station.
:::

## Manutenção de infraestrutura: live migration vs reboot migration

Embora instâncias em nuvem pareçam puramente virtuais, cada instância VM e bare metal executa em servidores físicos que periodicamente exigem atualizações de firmware, reparos de energia ou substituição de hardware. A OCI comunica manutenções físicas futuras de host por meio de notificações no Console, atributos da instância, OCI Events e pelo namespace de métricas **`oci_compute_infrastructure_health`** (`instance_status` e `maintenance_status`).

Dependendo do shape da instância e do evento de hardware, a OCI trata a manutenção de uma de duas maneiras principais:

| Método de manutenção | Impacto na carga de trabalho | Shapes suportados | Controle do cliente |
|---|---|---|---|
| **Live migration** | Interrupção mínima ou nula; a VM continua em execução | Shapes VM padrão suportados | Automatizada de forma transparente pela OCI |
| **Reboot migration** | Breve indisponibilidade enquanto a instância para e reinicia em host íntegro | Bare metal, DenseIO (NVMe local), GPU ou VMs onde live migration não é possível | Normalmente aviso de 14 a 16 dias; o cliente pode antecipar com `REBOOTMIGRATE` |

Durante a **live migration**, a OCI copia a memória e o estado da VM em execução pela rede interna para um host físico íntegro com interrupção mínima ou nula na carga de trabalho. Se a live migration estiver indisponível (por exemplo, em shapes com discos NVMe anexados localmente como DenseIO, shapes GPU ou instâncias bare metal, ou durante certas falhas de hardware), a OCI agenda uma **reboot migration**.

Para reboot migrations planejadas, a OCI normalmente fornece um **aviso antecipado de 14 a 16 dias** mostrando a data limite agendada de manutenção. Em vez de esperar o horário limite automatizado durante o horário comercial, administradores usam a **Customer-Managed VM Maintenance** para disparar a reboot migration proativamente durante uma janela de mudança aprovada.

:::predict Preveja antes de conferir: uma instância usando `VM.DenseIO.E4.Flex` com armazenamento NVMe local recebe um aviso de manutenção de infraestrutura de 15 dias. A OCI pode fazer live migration dessa instância sem reinicialização, e como o administrador deve evitar indisponibilidade diurna?
Não. Shapes com NVMe local (DenseIO) não podem passar por live migration padrão e exigem uma **reboot migration**. Para evitar indisponibilidade durante o dia, o administrador deve disparar proativamente uma ação **`REBOOTMIGRATE`** (via Console ou CLI) durante uma janela de manutenção aprovada fora do horário comercial antes da data limite agendada.
:::

## Verificando plugins do agente e disparando migração proativa com a CLI

Os comandos abaixo inspecionam a configuração dos plugins do Oracle Cloud Agent em uma instância e iniciam proativamente uma reboot migration durante uma janela de manutenção aprovada:

```bash
# Inspecionar o status dos plugins do Oracle Cloud Agent em uma instância
oci compute instance get \
  --instance-id ocid1.instance.oc1.phx.exampledb01 \
  --query 'data."agent-config"'

# Disparar proativamente uma reboot migration durante uma janela de mudança aprovada
oci compute instance action \
  --instance-id ocid1.instance.oc1.phx.exampledb01 \
  --action REBOOTMIGRATE
```

Aguarde até que `lifecycle-state` retorne para `RUNNING` e valide as verificações de integridade da aplicação antes de encerrar a janela de manutenção. Se uma ação de manutenção agendada falhar ao mover uma instância bare metal de forma limpa, consulte as métricas `oci_compute_infrastructure_health` e o histórico de manutenção da instância para confirmar se a OCI substituiu ou reconstruiu o host subjacente.

Para automatizar a visibilidade da equipe antes que o prazo de uma reboot migration chegue, crie uma regra do **OCI Events** correspondente a eventos de manutenção de infraestrutura do Compute e encaminhe-a para o **OCI Notifications** (e-mail, Slack ou webhook PagerDuty). Em camadas redundantes distribuídas em vários fault domains ou availability domains, sequencie ações proativas `REBOOTMIGRATE` um nó por vez após drenar conexões ativas do load balancer para que os nós íntegros restantes continuem atendendo tráfego de produção sem indisponibilidade perceptível ao cliente.

:::exam-lens Verificações de continuidade operacional para oci-1.2
Espere que questões na `1Z0-1072-26` conectem três ferramentas operacionais: habilitar plugins do **Oracle Cloud Agent** sem SSH, usar o **OS Management Hub** (com Management Stations para sub-redes privadas ou MACS para servidores fora da OCI) e escolher **`REBOOTMIGRATE`** proativo quando um shape de instância com NVMe local ou hardware dedicado não puder usar **live migration** automatizada.
:::
