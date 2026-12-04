---
id: netp-l-5.3
exam: netplus
lang: pt-br
title: "Solução de problemas em serviços de rede: endereçamento, DHCP, DNS, roteamento e VLAN"
summary: "Como diagnosticar problemas comuns de serviço: conflitos de IP, máscaras e gateways errados, esgotamento do DHCP e servidores falsos, falhas de DNS, erros de VLAN e de trunk, loops de roteamento e rotas ausentes, bloqueios por ACL e problemas de NTP."
---

## Cenário

O técnico de TI de um hotel tem cinco chamados abertos em um mesmo turno: um hóspede diz "conectado, sem Internet"; a impressora da recepção está inacessível desde que um notebook novo entrou na rede; os usuários da sala de conferências recebem endereços de uma faixa desconhecida 192.168.0.x; a nova VLAN das smart TVs não tem conectividade alguma; e a equipe remota alcança o sistema de reservas pelo IP, mas não pelo nome. Cada chamado é um problema de serviço diferente. Esta lição mostra como identificá-los rapidamente.

## O que você precisa saber

### Problemas de endereçamento

| Sintoma | Causa provável | Verificação |
|---|---|---|
| Endereço 169.254.x.x | DHCP inacessível | Servidor DHCP, relay, escopo, VLAN |
| Alcança hosts locais, mas não outras sub-redes | Gateway padrão errado ou ausente | `ipconfig`, gateway alcançável |
| Alguns hosts locais inacessíveis | Máscara de sub-rede errada | Compare a máscara com o plano de sub-redes |
| Conectividade intermitente, avisos de "IP duplicado" | Conflito de endereço IP | Tabela ARP, reservas DHCP, atribuições estáticas |
| Endereço de uma faixa inesperada | Servidor DHCP falso | DHCP snooping, localizar o dispositivo pelo MAC |
| Novos clientes não recebem endereço, os outros estão bem | Escopo DHCP esgotado | Uso do escopo, tempo de concessão (lease) |

### Problemas de DNS

- Nome falha, mas o IP funciona: servidor DNS inacessível, servidor DNS configurado errado, registro ausente ou cache desatualizado.
- Resposta errada: registro desatualizado, configuração de split-horizon incorreta, envenenamento de cache.
- Primeiro acesso lento: tempo esgotado em um servidor DNS primário inativo antes que o secundário responda.
- Ferramentas: `nslookup`, `dig`, `ipconfig /flushdns`, verificação do TTL.

### Problemas de VLAN e de comutação

- Porta na **VLAN errada** (porta de acesso mal configurada): o dispositivo recebe endereço de outra sub-rede ou não recebe nenhum.
- VLAN **ausente na lista de permitidas** do trunk: dispositivos dessa VLAN em um switch remoto não alcançam o gateway.
- **Incompatibilidade de VLAN nativa**: o tráfego vaza entre VLANs e os switches registram erros.
- VLAN não criada em um switch, ou SVI desligada.
- **Spanning tree** bloqueando a porta errada após uma mudança de topologia, gerando um caminho subótimo.

### Problemas de roteamento

- **Rota ausente**: o roteador não tem caminho para uma sub-rede; o traceroute para naquele roteador.
- **Loop de roteamento**: o traceroute mostra os mesmos saltos se repetindo até o TTL expirar.
- **Roteamento assimétrico**: o tráfego sai por um caminho e volta por outro, o que costuma quebrar firewalls com estado.
- **Rota padrão errada** ou rota de retorno ausente do lado remoto.
- Vizinhos de roteamento dinâmico que não se formam (área, temporizadores ou autenticação incompatíveis).

### Outros problemas de serviço

- **ACL ou regra de firewall** bloqueando uma porta: o ping funciona, mas a aplicação falha. Teste a porta com `Test-NetConnection` ou `nc`.
- **NTP**: horário errado quebra a autenticação Kerberos, os certificados e os logs.
- **Problemas de certificado**: certificados vencidos ou com nomes que não batem quebram os serviços HTTPS.
- **Pool de NAT ou PAT esgotado**: novas sessões de saída falham nos horários de pico.

### Sequência de solução de problemas de serviço

Quando um usuário diz "a rede caiu", percorra os serviços na ordem em que um cliente os utiliza:

1. **Link**: a interface está ativa, na velocidade correta?
2. **Endereço**: o cliente tem um endereço na sub-rede correta, com a máscara correta? Um endereço APIPA ou de faixa inesperada aponta para o DHCP.
3. **Gateway**: o cliente consegue dar ping no gateway padrão? Se não, verifique a VLAN, a SVI e a ARP.
4. **Além do gateway**: ele alcança um endereço IP em outra sub-rede ou na Internet? Se não, verifique rotas, ACLs e NAT.
5. **Nomes**: a resolução de nomes funciona e retorna o endereço correto? Se não, verifique as configurações de DNS, os registros e os caches.
6. **Aplicação**: a porta está aberta e o serviço responde? Teste a porta e leia os logs da aplicação.

A primeira etapa que falha indica qual serviço examinar. Registre o resultado de cada etapa no chamado para que uma escalação comece com fatos.

## Como funciona na prática

O turno do técnico:

1. **Hóspede "sem Internet"**: o notebook mostra `169.254.33.7`. Os outros hóspedes estão bem. O escopo DHCP de hóspedes mostra 250 de 250 endereços concedidos, com concessão de 7 dias. **Causa**: escopo esgotado. **Correção**: tempo de concessão reduzido para 4 horas e o escopo ampliado para um /22.
2. **Impressora da recepção**: o notebook novo foi configurado com o IP estático da impressora. O `arp -a` no gateway do switch mostra o IP da impressora alternando entre dois endereços MAC. **Causa**: conflito de IP. **Correção**: o notebook foi colocado em DHCP, a impressora recebeu uma reserva e o endereço foi excluído do escopo.
3. **Sala de conferências 192.168.0.x**: um hóspede conectou um roteador de viagem. O `show ip dhcp snooping binding` está vazio porque o snooping está desativado naquele switch. **Correção**: roteador de viagem removido, DHCP snooping ativado com apenas o uplink marcado como confiável.
4. **VLAN das smart TVs**: a VLAN existe no switch de acesso, mas:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

A VLAN 40 está ausente no trunk para o núcleo. **Correção**: `switchport trunk allowed vlan add 40`.

5. **Equipe remota pelo nome**: em um notebook remoto:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

O perfil da VPN usa split tunnel e não envia o servidor DNS interno. **Correção**: perfil da VPN atualizado para enviar os servidores DNS internos e o sufixo de domínio interno.

Cada correção é verificada com o usuário afetado, e o chamado registra a causa para a base de conhecimento.

## Armadilhas comuns

- **Presumir que "sem Internet" significa o link de Internet.** Verifique primeiro o endereço do cliente.
- **Endereços estáticos dentro de faixas DHCP.** Os conflitos vêm em seguida. Exclua-os ou reserve-os.
- **Esquecer o trunk ao adicionar uma VLAN.** A VLAN funciona em apenas um switch.
- **Testar apenas com ping.** O ICMP pode passar enquanto a porta da aplicação está bloqueada. Teste a porta.
- **Limpar o cache de DNS apenas no cliente.** Registros desatualizados podem estar no servidor ou em um cache de resolvedor com TTL longo.
- **Ignorar o caminho de retorno.** Uma rota que existe em um sentido não basta; verifique os dois sentidos.
- **Mudar várias configurações ao mesmo tempo.** Quando uma VLAN, uma rota e um registro DNS são editados juntos, você não sabe qual deles corrigiu ou quebrou o serviço. Faça uma mudança, teste e só então siga adiante.

## Foco do exame

- Diagnostique endereços APIPA, máscaras ou gateways errados, conflitos de IP, DHCP falso e esgotamento de escopo.
- Diagnostique problemas de DNS: servidor errado, registro ausente, cache desatualizado, DNS de split tunnel.
- Diagnostique problemas de VLAN: VLAN de acesso errada, listas de VLANs permitidas no trunk, incompatibilidade de VLAN nativa.
- Diagnostique problemas de roteamento: rotas ausentes, loops, caminhos assimétricos.
- Reconheça problemas de ACL, NTP, certificados e esgotamento de NAT.

## Resumo

- Comece pela configuração do próprio cliente: endereço, máscara, gateway, DNS.
- Problemas de DHCP aparecem como endereços APIPA, faixas estranhas ou nenhum endereço para novos clientes.
- Problemas de DNS aparecem como "funciona pelo IP, não pelo nome".
- Problemas de VLAN costumam se esconder na configuração do trunk.
- Problemas de roteamento aparecem no traceroute; verifique os dois sentidos.
