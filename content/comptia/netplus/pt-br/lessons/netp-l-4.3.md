---
id: netp-l-4.3
exam: netplus
lang: pt-br
title: "Recursos de segurança de rede e técnicas de defesa"
summary: "Como aplicar as defesas de rede: hardening de dispositivos, ACLs e regras de firewall, NAC e 802.1X, port security, sub-redes protegidas, IDS e IPS, filtragem de conteúdo, segurança de VPN e de Wi-Fi, e gerenciamento seguro."
---

## Cenário

Um grupo de clínicas médicas com quatro unidades passou por uma avaliação de riscos que gerou uma lista de problemas: os switches ainda usam senhas padrão e rodam serviços que não são usados, qualquer dispositivo ligado a uma tomada de parede ganha acesso à rede, o servidor público do portal do paciente fica na rede interna, não há detecção de intrusão e a equipe pode navegar em qualquer site. O provedor de TI precisa transformar esses problemas em defesas concretas sem interromper o atendimento nas clínicas.

## O que você precisa saber

### Hardening de dispositivos

- Troque as **credenciais padrão**, use contas individuais com AAA centralizado (RADIUS ou TACACS+), e exija senhas fortes e MFA sempre que o equipamento suportar.
- **Desative serviços e portas não utilizados**: Telnet, gerenciamento por HTTP, protocolos sem uso; desligue as portas de switch não utilizadas e coloque-as em uma VLAN sem uso.
- **Aplique patches de firmware** e acompanhe os avisos de segurança dos fabricantes.
- Use **protocolos seguros**: SSH, HTTPS, SNMPv3, SFTP.
- Configure um **banner de login**, tempos limite de sessão e envio de logs para um servidor central.
- Mantenha uma **configuração base reforçada** e compare os dispositivos com ela.

### Listas de controle de acesso e regras de firewall

Uma **ACL** é uma lista ordenada de instruções de permitir e negar, aplicada a uma interface ou a uma VLAN. As regras são verificadas de cima para baixo, a primeira correspondência vence, e um **deny implícito** no final descarta tudo o que não foi permitido. Firewalls acrescentam **inspeção com estado** (acompanham as conexões e permitem as respostas automaticamente), reconhecimento de aplicações nos **firewalls de nova geração (NGFW)**, identidade do usuário e listas de ameaças. Escreva as regras do específico para o geral, documente a finalidade de cada uma e revise-as com regularidade.

### Controle de acesso à rede

O **NAC** verifica dispositivos e usuários antes de liberar o acesso à rede:

- Controle de acesso por porta **IEEE 802.1X**: o **suplicante** (dispositivo) se autentica no **autenticador** (switch ou AP), que repassa as credenciais a um **servidor de autenticação** (RADIUS). Até que a autenticação seja bem-sucedida, a porta deixa passar apenas o tráfego de autenticação.
- **MAC authentication bypass (MAB)** para dispositivos que não conseguem usar 802.1X (impressoras, alguns equipamentos médicos), com cuidado, porque os MACs podem ser falsificados.
- **Avaliação de postura** verifica o nível de patches, antivírus e criptografia, e pode colocar dispositivos não conformes em uma VLAN de quarentena.
- **Port security** limita quantos MACs e quais MACs podem usar uma porta.

### Zonas e sub-redes protegidas

Uma **sub-rede protegida** (historicamente chamada de DMZ) abriga serviços que precisam ser acessíveis pela internet, como um portal web ou um gateway de e-mail, entre o lado externo e a rede interna. As regras do firewall permitem que a internet alcance apenas esses serviços, e que a sub-rede protegida alcance a rede interna somente para necessidades específicas. A **segmentação** e a **microssegmentação** aplicam a mesma ideia dentro da rede.

### Detecção e prevenção

- Um **IDS** (sistema de detecção de intrusão) monitora o tráfego e gera alertas; um **IPS** (sistema de prevenção de intrusão) fica em linha e pode bloquear. Os métodos de detecção são **baseados em assinatura** (padrões conhecidos) e **baseados em anomalia** (comportamento incomum). Podem ser de rede (NIDS/NIPS) ou de host (HIDS/HIPS).
- **Honeypots** detectam atacantes que sondam lugares onde nenhum usuário legítimo deveria estar.

### Filtragem de conteúdo e outros controles

- **Filtragem de URL e de DNS** bloqueia categorias maliciosas e impróprias.
- **Gateways de segurança de e-mail** filtram phishing e malware.
- **Prevenção contra vazamento de dados (DLP)** detecta dados sensíveis saindo da rede.
- **Geofencing** restringe o acesso por localização.

### Segurança de Wi-Fi e de VPN

WPA3 ou WPA2-Enterprise com 802.1X, isolamento de visitantes, detecção de APs falsos; VPNs com criptografia forte e MFA (veja a lição sobre acesso remoto).

| Problema encontrado | Controle |
|---|---|
| Senhas padrão, serviços sem uso | Base de hardening, AAA, desativar serviços |
| Qualquer dispositivo ganha acesso | 802.1X com MAB para exceções, verificações de postura |
| Servidor público na rede interna | Sub-rede protegida com regras rígidas de firewall |
| Nenhuma detecção | IDS/IPS e logs centralizados |
| Navegação sem restrição | Filtragem de DNS ou de URL |

### Revisão de regras e menor privilégio

As bases de regras de firewall crescem com os anos. Revise-as pelo menos uma vez por ano: remova regras sem nenhum acerto, substitua regras amplas (qualquer origem, qualquer porta) por regras específicas, confirme que cada regra tem um responsável e uma referência de chamado, e verifique se o registro de tráfego negado está ativo. Aplique também o menor privilégio ao acesso de gerenciamento: os engenheiros recebem apenas o papel mínimo de que precisam em cada classe de equipamento.

## Como funciona na prática

A implantação feita pelo provedor, clínica por clínica:

1. **Hardening**: nova base para switches e firewalls, contas de administrador locais removidas exceto uma conta de emergência guardada em cofre, TACACS+ para os engenheiros, somente SSH, SNMPv3, portas sem uso desligadas e movidas para a VLAN 999.
2. **802.1X nas tomadas de parede** com RADIUS, em **modo de monitoramento** por duas semanas para ver quais dispositivos falham, e depois a aplicação da regra. Os equipamentos médicos que não conseguem usar 802.1X usam MAB com perfilamento e ficam em uma VLAN restrita.

```
aaa new-model
aaa authentication dot1x default group radius
dot1x system-auth-control
interface range GigabitEthernet1/0/1 - 40
 switchport mode access
 authentication port-control auto
 mab
 dot1x pae authenticator
```

3. **Sub-rede protegida**: o portal do paciente é movido para uma zona de firewall separada. Regras:

```
Allow  INTERNET -> PORTAL     TCP 443
Allow  PORTAL   -> APP-DB     TCP 5432 (apenas um host de banco de dados)
Deny   PORTAL   -> INTERNAL   any (log)
Deny   INTERNET -> INTERNAL   any (log)
```

4. **IPS** ativado no NGFW para o tráfego de e de para o portal, com alertas enviados ao SIEM.
5. **Filtragem de DNS** para todas as clínicas, bloqueando as categorias de malware, phishing e conteúdo adulto, com um processo de solicitação para exceções.

A avaliação de acompanhamento encerra os cinco problemas.

## Armadilhas comuns

- **Aplicar 802.1X no primeiro dia.** Impressoras e equipamentos médicos perdem o acesso. Comece em modo de monitoramento e crie as exceções.
- **ACLs com a regra de negação acima das permissões.** A primeira correspondência vence, então o tráfego é bloqueado de forma inesperada. Ordene as regras com cuidado.
- **Regras temporárias do tipo "any any".** Elas acabam virando permanentes. Use regras específicas, com data de expiração e revisão.
- **Hosts da sub-rede protegida com acesso amplo para dentro.** Um portal comprometido alcança tudo. Permita apenas os fluxos necessários.
- **IPS em modo de bloqueio sem ajuste.** Falsos positivos bloqueiam os sistemas da clínica. Ajuste primeiro em modo de detecção.
- **Fazer o hardening uma vez e nunca mais.** Os dispositivos se desviam da configuração. Compare com a base continuamente.
- **Confiar demais no MAC authentication bypass.** Endereços MAC são fáceis de copiar. Coloque os dispositivos MAB em VLANs restritas, com apenas o acesso de que precisam, e use o perfilamento de dispositivos para identificar um notebook se passando por impressora.

## Foco do exame

- Aplique o hardening de dispositivos: credenciais, serviços, patches e protocolos seguros.
- Leia e ordene regras de ACL e de firewall, incluindo o deny implícito.
- Explique o NAC, os papéis do 802.1X, o MAB, as verificações de postura e o port security.
- Projete sub-redes protegidas e segmentação.
- Escolha entre IDS ou IPS, detecção por assinatura ou por anomalia, e filtragem de conteúdo.

## Resumo

- Dispositivos reforçados não têm padrões, não têm serviços sem uso e usam apenas protocolos seguros.
- ACLs e firewalls filtram o tráfego em ordem, com um deny implícito.
- 802.1X e NAC decidem quais dispositivos e usuários recebem acesso.
- Sub-redes protegidas isolam os serviços públicos das redes internas.
- IDS, IPS e filtragem de conteúdo detectam e bloqueiam ameaças.
