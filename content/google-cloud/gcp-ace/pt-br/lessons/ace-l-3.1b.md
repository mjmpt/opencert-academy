---
id: ace-l-3.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: pt-br
title: "Gerenciando VMs: snapshots, imagens, redimensionamento e correções"
summary: "Faça backup e restauração de discos com snapshots e imagens, redimensione VMs e discos e mantenha os sistemas operacionais atualizados com o VM Manager."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/disks/snapshots
    title: "Disk snapshots (Google Cloud)"
    checked: 2026-11-23
    expect: ["snapshot", "schedule"]
  - url: https://cloud.google.com/compute/docs/images
    title: "Images (Google Cloud)"
    checked: 2026-11-23
    expect: ["image"]
  - url: https://cloud.google.com/compute/docs/os-patch-management
    title: "OS patch management (Google Cloud)"
    checked: 2026-11-23
    expect: ["patch", "vm manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Uma VM que hospeda uma ferramenta de relatórios legada ficou sem espaço em disco na segunda-feira, e na quarta-feira uma atualização ruim corrompeu a configuração dela. Ninguém tinha um backup. A equipe de segurança também quer que toda VM Linux seja corrigida todo mês, com um relatório. Você configura o redimensionamento, os snapshots agendados, uma imagem de referência e as correções automatizadas.
:::

## Snapshots, imagens e patches de VM

### Snapshots

Um **snapshot** é uma cópia de um disco em um instante. O primeiro snapshot copia o disco inteiro, e os seguintes guardam apenas as mudanças desde o snapshot anterior, então uma cadeia custa menos do que cópias completas. Os snapshots são recursos globais, armazenados em uma localização do Cloud Storage que você escolhe (multirregional ou regional), e podem restaurar um disco em qualquer zona. Os tipos incluem snapshots **standard** e **archive** (mais baratos, mantidos por pelo menos 90 dias), e **snapshots instantâneos**, que são muito rápidos e permanecem na zona, bons para uma reversão rápida, mas não para recuperação de desastres.

Um **agendamento de snapshots** é uma política de recurso anexada aos discos. Ele define frequência, horário de início e **retenção** (por exemplo, manter 14 dias), para que os snapshots antigos sejam excluídos automaticamente. Os snapshots são consistentes com uma queda, a menos que você coloque o sistema de arquivos ou a aplicação em estado de repouso antes de tirá-los. Para bancos de dados, use o método de backup do próprio mecanismo ou uma abordagem de snapshot consistente com a aplicação.

### Imagens e imagens de máquina

Uma **imagem** é um template de disco de inicialização. Você cria uma imagem personalizada a partir de um disco, de um snapshot ou de outra imagem, coloca-a em uma **família de imagens** e a usa para novas VMs e templates. Uma **imagem de referência (golden image)** tem o sistema operacional reforçado e os agentes instalados, para que toda nova VM comece igual. Uma **imagem de máquina** captura toda a configuração da VM e todos os seus discos, útil para clonar ou fazer backup de uma VM completa. Use os estados de descontinuação para aposentar uma imagem antiga com segurança, enquanto ainda permite que os usuários existentes a utilizem.

### Redimensionamento

| Ação | Indisponibilidade | Observações |
|---|---|---|
| Aumentar o tamanho do disco | Nenhuma | Depois, aumente a partição e o sistema de arquivos dentro do sistema convidado |
| Reduzir o tamanho do disco | Não suportado | Crie um disco menor e copie os dados |
| Trocar o tipo de máquina | A VM precisa estar parada | Pare, troque, inicie |
| Adicionar vCPU ou memória com um tipo personalizado | A VM precisa estar parada | Mesmo procedimento |
| Mover a VM para outra zona | Exige parada, via snapshot ou comando de movimentação | Planeje como uma mudança |

### Gerenciamento de correções com o VM Manager

O **VM Manager** inclui o **OS Patch Management**. O **agente OS Config** roda em cada VM, e uma **implantação de correções** agenda atualizações nas VMs selecionadas por zona, rótulo ou nome. Você pode executar jobs de correção pontuais ou implantações recorrentes, definir o comportamento de reinicialização, adicionar scripts de pré e pós-correção e obter um relatório de conformidade. Windows e Linux são suportados. O VM Manager exige que a API do OS Config esteja ativada e que o metadado `enable-osconfig=TRUE` esteja definido no projeto ou nas VMs.

## Fazer backup, redimensionar e aplicar patches

Redimensione o disco inteiro sem parar a VM:

```bash
gcloud compute disks resize reporting-disk --zone=europe-west4-a --size=200GB
gcloud compute ssh reporting-1 --zone=europe-west4-a --tunnel-through-iap --command="sudo growpart /dev/sda 1 && sudo resize2fs /dev/sda1"
```

Crie um agendamento de snapshots para que a perda de quarta-feira não se repita, e anexe-o:

```bash
gcloud compute resource-policies create snapshot-schedule daily-14d \
  --region=europe-west4 --max-retention-days=14 \
  --start-time=01:00 --daily-schedule --on-source-disk-delete=keep-auto-snapshots \
  --storage-location=eu

gcloud compute disks add-resource-policies reporting-disk --zone=europe-west4-a \
  --resource-policies=daily-14d
```

Tire um snapshot manual antes de mudanças arriscadas e restaure-o em um novo disco se a mudança falhar:

```bash
gcloud compute disks snapshot reporting-disk --zone=europe-west4-a --snapshot-names=before-upgrade
gcloud compute disks create reporting-disk-restored --zone=europe-west4-a --source-snapshot=before-upgrade
```

Para substituir o disco de inicialização de uma VM, pare-a, desanexe o disco de inicialização antigo, anexe o disco restaurado como inicialização e inicie-a. Crie uma imagem de referência a partir de uma VM preparada:

```bash
gcloud compute instances stop golden-vm --zone=europe-west4-a
gcloud compute images create web-golden-2026-11 --source-disk=golden-vm --source-disk-zone=europe-west4-a \
  --family=web-golden --storage-location=eu
```

Aplique correções em todas as VMs com o rótulo `env=prod` no primeiro domingo do mês, às 03:00, reiniciando se for necessário:

```bash
gcloud compute os-config patch-deployments create monthly-linux \
  --file=patch-deployment.yaml
```

```yaml
instanceFilter:
  groupLabels:
    - labels: { env: prod }
patchConfig:
  rebootConfig: DEFAULT
  apt: { type: DIST }
recurringSchedule:
  timeZone: { id: Europe/Amsterdam }
  timeOfDay: { hours: 3 }
  monthly:
    weekDayOfMonth: { weekOrdinal: 1, dayOfWeek: SUNDAY }
duration: 7200s
rollout:
  mode: ZONE_BY_ZONE
  disruptionBudget: { percentage: 20 }
```

A implantação `ZONE_BY_ZONE` com um orçamento de interrupção aplica as correções uma zona por vez e limita quantas VMs ficam fora do ar juntas, o que evita uma nova queda causada por reinicializações simultâneas.

### Comparando as ferramentas de proteção

| Ferramenta | Protege contra | Restaura |
|---|---|---|
| Agendamento de snapshots | Corrupção, exclusão de dados | Um disco até um ponto no tempo |
| Imagem de máquina | Perda da definição completa da VM | A VM com os seus discos |
| Imagem personalizada | Compilações lentas ou inconsistentes | Novas VMs idênticas |
| Disco persistente regional | Falha de zona | Failover automático, sem ponto no tempo |

### Um calendário de manutenção que funciona

Combine as ferramentas em uma rotina. Os agendamentos de snapshots rodam todo dia e mantêm 14 dias. Uma imagem de referência é reconstruída todo mês, depois das correções, e um novo template de instância aponta para a nova família de imagens, de modo que as atualizações contínuas dos MIGs entreguem VMs corrigidas sem correção no local. VMs de longa duração e insubstituíveis, como o servidor de relatórios, são corrigidas no local com o VM Manager. Faça um exercício de restauração a cada trimestre: crie um disco a partir do snapshot da noite anterior, anexe-o a uma VM de teste e verifique se a aplicação inicia. Um backup que nunca foi restaurado é uma esperança, não um controle.

Os custos se acumulam discretamente. Snapshots de muitos discos grandes com retenção longa são um item comum na fatura, e snapshots órfãos de discos excluídos permanecem, a menos que o agendamento tenha sido criado com o comportamento `delete-auto-snapshots` para a exclusão do disco de origem. Revise a lista de snapshots por idade todo mês, rotule os snapshots por responsável e defina a retenção conforme a política exige, e não conforme parece seguro.

## Pontos de atenção operacionais

- **Depender de um disco regional como backup.** Ele replica as gravações, inclusive a corrupção. Os snapshots dão recuperação para um ponto no tempo.
- **Esquecer de aumentar o sistema de arquivos.** O disco ficou maior, mas o sistema operacional ainda mostra o tamanho antigo.
- **Snapshots sem retenção.** O armazenamento cresce para sempre e o custo acompanha.
- **Tratar um snapshot como consistente com a aplicação.** Libere ou coloque os bancos de dados em repouso antes.
- **Corrigir todas as VMs ao mesmo tempo.** Use implantações zona por zona com um orçamento de interrupção.
- **Excluir uma imagem que os templates ainda referenciam.** Novas VMs então falham ao ser criadas.

:::warning Não é possível reduzir um Persistent Disk no próprio lugar
É possível **aumentar** um Persistent Disk do Compute Engine online, sem indisponibilidade, e depois estender o sistema de arquivos do sistema operacional convidado. Porém, não é possível reduzir diretamente um disco existente. Para diminuir o tamanho, crie um disco menor, copie os dados necessários, verifique a integridade e troque o mount de forma controlada.
:::

:::predict Uma equipe precisa aplicar patches em 40 VMs Linux de dois projetos todo domingo à noite, com acompanhamento automático antes do patch e ondas de implantação controladas. Qual recurso integrado do Compute Engine ajuda?
O **VM Manager** (OS Patch Management) agenda implantações de patches em grupos de VMs identificadas por labels, usando orçamentos de interrupção, e acompanha a conformidade dos patches diretamente no console.
:::

:::exam-lens O que o exame testa
- Escolha snapshots, imagens ou imagens de máquina conforme a necessidade de recuperação ou de clonagem.
- Configure um agendamento de snapshots com retenção.
- Redimensione discos e tipos de máquina e saiba quais exigem indisponibilidade.
- Use implantações de correção do VM Manager com rótulos e limites de implantação.
- Saiba que os discos podem crescer, mas não encolher.
:::
