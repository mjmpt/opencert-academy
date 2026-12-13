---
id: cysa-l-3.3b
exam: cysa
lang: pt-br
title: 'Técnicas de resposta a incidentes: contenção, erradicação e recuperação'
summary: Como escolher e aplicar contenção (isolamento, segmentação, ações em contas e credenciais), remover pontos de apoio do invasor, reconstruir e restaurar com segurança, validar a recuperação e monitorar o retorno do invasor.
---

## Cenário

A investigação da empresa de engenharia confirma que um invasor usou uma senha vazada de conta de serviço pela VPN, roubou credenciais em um servidor de arquivos e se moveu para outros três servidores, incluindo um controlador de domínio. O comandante do incidente precisa agora de um plano de contenção e erradicação que remova o invasor, não apenas o malware encontrado, e de um plano de recuperação que restaure os serviços sem permitir nova entrada.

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
Containment (Day 1)
  - Isolate FS-01, FS-02, APP-01 via EDR; restrict DC-02 to admin VLAN only
  - Disable svc-backup; block attacker VPN source IPs; require MFA on VPN for all users
  - Block SMB/RDP between server VLANs except from admin jump hosts
Eradication (Day 2-3)
  - Hunt for persistence across all servers: scheduled tasks, services, WMI subscriptions
  - Remove 2 attacker accounts found in AD; remove "Domain Admins" from svc-backup
  - Reset all privileged and service account passwords; rotate KRBTGT twice, 10 hours apart
  - Patch the VPN appliance; review VPN logs for other suspicious logins
Recovery (Day 3-7)
  - Rebuild FS-01, FS-02, APP-01 from gold images; restore file data from pre-13:30 backup
  - DC-02: rebuild and re-promote after cleanup verification
  - Monitoring: alerts on svc-backup, attacker IPs, LSASS access, new admin group members
Validation
  - Purple team re-runs credential dumping and lateral movement techniques -> detected and blocked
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

## Erros comuns

- **Remover somente o malware** e deixar contas e credenciais do invasor.
- **Conter parcialmente** e alertar o invasor, levando-o a ações destrutivas.
- **Restaurar de backups feitos após o comprometimento.**
- **Reativar sistemas sem reforço e monitoramento.**
- **Esquecer o vetor de acesso inicial**, permitindo que o invasor volte.

## Foco do exame

- Escolha métodos de contenção como isolamento, segmentação, ações em contas e bloqueios de rede.
- Planeje a erradicação de persistência, contas, credenciais e vetor de acesso inicial.
- Recupere reconstruindo sistemas, restaurando backups limpos, reforçando, validando e monitorando.
- Use controles compensatórios quando correções permanentes atrasarem.

## Resumo

- Contenha rapidamente, mas coordene as ações para não alertar o invasor.
- Remova todos os pontos de apoio, não apenas o primeiro malware encontrado.
- Redefina credenciais comprometidas, inclusive contas de serviço e privilegiadas.
- Reconstrua usando imagens conhecidas como boas e restaure backups limpos.
- Monitore atentamente após a recuperação e valide com testes.
