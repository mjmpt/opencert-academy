---
id: cysa-l-3.3b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.3
lang: pt-br
title: 'Técnicas de resposta a incidentes: contenção, erradicação e recuperação'
summary: Como escolher e aplicar contenção (isolamento, segmentação, ações em contas e credenciais), remover pontos de apoio do invasor, reconstruir
  e restaurar com segurança, validar a recuperação e monitorar o retorno do invasor.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-11-24
  expect:
  - forensic
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-11-24
  expect:
  - tactics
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
A investigação da empresa de engenharia confirma que um invasor usou uma senha vazada de conta de serviço pela VPN, roubou credenciais em um servidor de arquivos e se moveu para outros três servidores, incluindo um controlador de domínio. O comandante do incidente precisa agora de um plano de contenção e erradicação que remova o invasor, não apenas o malware encontrado, e de um plano de recuperação que restaure os serviços sem permitir nova entrada.
:::

## O que você precisa saber

### Métodos de contenção

| Método | Exemplo | Compensação |
|---|---|---|
| Isolamento de host | Contenção de rede pelo EDR, desconexão, VLAN de quarentena | Interrompe a propagação; o host fica indisponível |
| Segmentação | Regras de firewall entre zonas, bloqueio de protocolos laterais (SMB, RDP, WinRM) | Pode afetar operações |
| Ações em contas | Desativar contas, redefinir senhas, revogar sessões e tokens | Usuários ficam temporariamente sem acesso |
| Bloqueios de rede | Bloquear domínios e IPs C2 no proxy, DNS e firewall | O invasor pode mudar de infraestrutura |
| Interrupção do serviço | Tirar do ar uma aplicação comprometida | Impacto no negócio |
| Remoção do balanceador de carga | Drenar um servidor web comprometido | Reduz a capacidade |

**Contenção de curto prazo** interrompe os danos imediatos. **Contenção de longo prazo** mantém os sistemas utilizáveis com controles temporários enquanto a erradicação é preparada. Coordene as ações para não alertar o invasor sobre medidas parciais e levar a uma mudança de tática. Em invasões avançadas, às vezes a equipe planeja uma “expulsão” coordenada em um horário escolhido.

### Erradicação

A erradicação remove todos os pontos de apoio:

- Malware, web shells, tarefas agendadas, serviços, chaves Run do registro e outros mecanismos de **persistência**.
- **Contas criadas pelo invasor**, grupos adicionados, chaves de API, consentimentos de aplicativos OAuth e regras de caixa de correio.
- **Credenciais comprometidas:** redefina senhas de usuários e contas de serviço afetados. Em comprometimentos do Active Directory, redefina contas privilegiadas e troque duas vezes a senha da conta KRBTGT, seguindo a orientação do fabricante.
- **Vetor de acesso inicial:** aplique patch à vulnerabilidade, feche o serviço exposto e exija MFA na VPN.

Use a linha do tempo e o mapeamento ATT&CK para revisar cada tática utilizada pelo invasor e não deixar nada para trás.

### Recuperação

- **Reconstrua** sistemas comprometidos a partir de imagens conhecidas como boas, em vez de tentar limpá-los quando a confiança foi perdida.
- **Restaure dados** de backups anteriores ao comprometimento, depois de verificá-los.
- **Reforce** os sistemas antes de reativá-los: patches, linhas de base de configuração e remoção de acessos desnecessários.
- **Valide:** teste o funcionamento, procure indicadores de comprometimento e compare a integridade dos arquivos.
- **Monitore** atentamente por semanas. Procure os indicadores e técnicas conhecidos do invasor.
- **Retorne à operação normal** por etapas, começando pelos serviços de menor risco.

### Controles compensatórios durante a recuperação

Quando uma correção permanente demora, por exemplo, porque o fabricante ainda não publicou o patch, use **controles compensatórios**: patch virtual em WAF ou IPS, monitoramento adicional, acesso restrito ou limites temporários do serviço.

### Comunicação

Mantenha as partes interessadas informadas sobre o status, horários previstos de restauração e ações exigidas dos usuários, como redefinir senhas. Coordene com o jurídico o que pode ser comunicado externamente.

### Confirme que o invasor foi removido

A recuperação não termina quando os sistemas voltam a funcionar. Por várias semanas, faça buscas direcionadas por técnicas e indicadores do invasor, revise diariamente mudanças em grupos privilegiados, monitore nova persistência em hosts reconstruídos e alerte sobre logins vindos da infraestrutura conhecida do invasor. Compare linhas de base após a recuperação com imagens limpas para encontrar alterações inesperadas. Se os indicadores reaparecerem, trate como novo incidente relacionado ao anterior e revise o que faltou na erradicação.

### Lições para acelerar a contenção

Meça quanto cada etapa de contenção levou e o que a atrasou: EDR ausente em alguns servidores, falta de autoridade pré-aprovada para desativar contas de serviço ou indefinição sobre quem administra a rede. Cada atraso vira uma melhoria, como aprovar previamente ações de contenção para cenários comuns, reduzindo o tempo da próxima resposta.

### Particularidades de nuvem e SaaS

Em ambientes de nuvem, a contenção usa grupos de segurança, ACLs de rede e políticas de identidade em vez de cabos. Revogue access keys, troque segredos, remova funções IAM maliciosas e permissões concedidas a aplicativos OAuth e procure recursos criados pelo invasor em outras regiões, como instâncias de cryptomining.

## Como funciona na prática

```text
Contenção (Dia 1)
  - Isolar FS-01, FS-02 e APP-01 pelo EDR; restringir DC-02 somente à VLAN administrativa
  - Desativar svc-backup; bloquear IPs de origem da VPN do invasor; exigir MFA na VPN para todos os usuários
  - Bloquear SMB/RDP entre VLANs de servidores, exceto a partir de hosts de salto administrativos
Erradicação (Dia 2-3)
  - Procurar persistência em todos os servidores: tarefas agendadas, serviços, assinaturas WMI
  - Remover 2 contas do invasor encontradas no AD; remover "Domain Admins" de svc-backup
  - Redefinir senhas de todas as contas privilegiadas e de serviço; rotacionar KRBTGT duas vezes, com intervalo de 10 horas
  - Aplicar patch no appliance de VPN; revisar logs da VPN em busca de outros logins suspeitos
Recuperação (Dia 3-7)
  - Reconstruir FS-01, FS-02 e APP-01 a partir de imagens padrão; restaurar dados de arquivos do backup anterior a 13:30
  - DC-02: reconstruir e promover novamente após verificar a limpeza
  - Monitoramento: alertas para svc-backup, IPs do invasor, acesso a LSASS, novos membros de grupos administrativos
Validação
  - Equipe roxa repete técnicas de despejo de credenciais e movimento lateral -> detectadas e bloqueadas
```

Verifique novos administradores locais e tarefas agendadas durante a erradicação:

```text
PS> Get-LocalGroupMember -Group "Administrators"
PS> Get-ScheduledTask | Where-Object {$_.Date -gt (Get-Date).AddDays(-14)}
```

### Quando escalar a erradicação

Se o invasor alcançou controladores de domínio ou provedores de identidade, todo o sistema de identidade pode ter perdido a confiabilidade. Esses casos muitas vezes exigem especialistas, um plano completo de recuperação de identidade e, às vezes, a reconstrução do diretório. Decida cedo se os recursos internos são suficientes.

### Verificações finais antes do encerramento

Antes de fechar o incidente, confirme que todas as credenciais afetadas foram redefinidas, que todos os sistemas reconstruídos estão nas ferramentas de monitoramento, que os backups dos sistemas restaurados voltaram a funcionar e que o vetor de acesso inicial foi corrigido e testado. Registre cada verificação com data e responsável no caso.

Só então o comandante do incidente encerra o caso, com uma nota breve que aponta para o relatório final e para a lista de ações de melhoria ainda abertas.

### Exemplo resolvido: conter, verificar e então ampliar o escopo

Um alerta de monitoramento em um servidor interno de aplicação é corroborado por um acesso incomum de uma conta. O responsável pelo serviço confirma lentidão em um fluxo de clientes, e os registros de identidade mostram que a conta também acessou um segundo host gerenciado. O responsável pelo incidente registra os fatos separadamente da hipótese de que ambos os hosts têm a mesma causa. O responsável pela conta confirma que ela não participa de uma tarefa de manutenção agendada.

A equipe de resposta verifica no plano de incidentes quem tem autoridade para suspender a conta e isolar um servidor. Primeiro preserva os registros relevantes de identidade, endpoint e aplicação; depois pede ao aprovador designado que autorize a ação eficaz menos disruptiva. A conta é suspensa e as sessões ativas são revogadas por ferramentas administrativas aprovadas. Operações isola o primeiro host do serviço normal sob a autoridade de alteração documentada. A equipe monitora o fluxo dos clientes e fornece ao responsável pelo serviço uma atualização clara de estado.

A contenção não termina quando o alerta para. Os analistas revisam o segundo host, a atividade relacionada à conta e os logs do serviço em busca de acesso contínuo. Se o segundo host mostrar atividade correspondente, o escopo do incidente é atualizado e aplica-se o mesmo processo de aprovação. Caso contrário, a equipe registra as fontes verificadas e o intervalo de tempo. Isso evita tanto o encerramento prematuro quanto a afirmação sem suporte de que todos os sistemas foram afetados.

A erradicação segue a causa e o escopo confirmados. Os respondentes removem o acesso não autorizado, corrigem a falha subjacente e verificam o resultado antes da recuperação. A recuperação restaura o serviço de fontes confiáveis com monitoramento reforçado. O caso registra cada ação, aprovação, efeito e referência de evidência para que outro respondente entenda a decisão depois.

:::predict Um alerta do servidor foi confirmado, o responsável relata impacto para clientes e os respondentes veem a mesma conta em um segundo host gerenciado. Qual decisão de contenção deve ser preparada?
Trate os dois hosts e a conta como escopo em expansão, preserve os registros relevantes e apresente ao comandante opções delimitadas que reduzam o risco e considerem o impacto no serviço. Confirme quais ações são autorizadas, quem pode aprová-las e quais evidências devem ser coletadas primeiro. Desabilitar uma conta ou isolar um host pode ser apropriado segundo o plano, mas a escolha depende do acesso atual, da necessidade de negócio e dos requisitos de evidência. Verifique novamente o segundo host após cada ação e documente motivo e resultado. Não confunda a remoção de um artefato visível com a eliminação da causa subjacente.
:::

:::warning Erros comuns
- **Remover somente o malware** e deixar contas e credenciais do invasor.
- **Conter parcialmente** e alertar o invasor, levando-o a ações destrutivas.
- **Restaurar de backups feitos após o comprometimento.**
- **Reativar sistemas sem reforço e monitoramento.**
- **Esquecer o vetor de acesso inicial**, permitindo que o invasor volte.
:::

:::exam-lens Foco do exame
- Escolha métodos de contenção como isolamento, segmentação, ações em contas e bloqueios de rede.
- Planeje a erradicação de persistência, contas, credenciais e vetor de acesso inicial.
- Recupere reconstruindo sistemas, restaurando backups limpos, reforçando, validando e monitorando.
- Use controles compensatórios quando correções permanentes atrasarem.
:::

## Resumo

- Contenha rapidamente, mas coordene as ações para não alertar o invasor.
- Remova todos os pontos de apoio, não apenas o primeiro malware encontrado.
- Redefina credenciais comprometidas, inclusive contas de serviço e privilegiadas.
- Reconstrua usando imagens conhecidas como boas e restaure backups limpos.
- Monitore atentamente após a recuperação e valide com testes.
