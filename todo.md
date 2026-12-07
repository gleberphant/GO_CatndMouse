# todo
[x] implementar camera
[x] implementar movimento
[x] implementar acoes : .1. pegar itens/queijo .2. morrer se tocar no  inimigo/gato
[x] passar pontuação entre uma fase e outra
[x] implementar vidas;
[x] implementar barra de fome; qndo anda o rato passa fome
[x] implementar inteligencia inimigos: descansando, patrulhando e perseguindo
[] Sprites animados usando o sprite.go 
[] desenhar mapa
[] carregar mapa de arquivo
[] Save/Load em JSON conectado ao botão SALVAR e CONTINUAR do menu
[] Bússola / seta apontando para o queijo fora da visão
[] Tocas de Rato (Safe Zones):
[] Variedade de itens : Queijo Dourado: vale mais pontos e enche a fome toda; Pimenta : boost temporário de velocidade e visão
[] Armadilhas: Queijo Estragado: causa lentidão ; Ratoeira: paralisa o rato por um tempo.

# gameplay e regras

- jogador controla um rato que precisa comer queijo e fugir dos gatos;
- quando  rato anda aumenta fome; ficar parado aumenta menos fome
- quando rato come queijo recupera fome e ganha pontos
- quando rato come todos queijos da fase, passa de nível
- gato pode perseguir, patrulhar ou descansar
- gato também possui fome
- gato com fome persegue o rato
- gato quando acerta rato, recupera fome e vai em descansar


# projeto

## Etapa 1 — Fechar o núcleo jogável (curto prazo)

* Barra de Fome (do seu todo.md): desce mais rápido andando (e bem devagar parado); comer queijo recupera fome; se chegar a 0, o rato perde vida periodicamente ou fica lento.

* Reativar o Tilemap (.tmj/.tsj em resources/) + colisão separada por eixo (X e Y): para o rato deslizar nas paredes do labirinto em vez de travar.

* IA básica dos Gatos (Strategy):
Patrulhando: anda pelos corredores e muda de direção ao bater em parede.
Perseguindo: se o rato entrar no campo de visão do gato, ele acelera e persegue por alguns segundos.

* Sprites animados usando o sprite.go (adicionar um acumulador de tempo com rl.GetFrameTime() para trocar currentFrame e rotacionar pela direção do movimento).

* Save/Load em JSON conectado ao botão SALVAR e CONTINUAR do menu (com opção [M] Voltar ao Menu na tela de Pause).

## Etapa 2 — Mecânicas que valorizam seu diferencial de "Visão + Vultos" (médio prazo)
* Correr (Shift) vs. Furtivo: correr dá velocidade extra para escapar, mas consome o dobro de fome e gera um círculo de "barulho" que atrai gatos próximos.

* Tocas de Rato (Safe Zones): buracos espalhados pelo mapa onde gatos não entram — ótimo para despistar uma perseguição, mas a fome impede o jogador de ficar escondido para sempre.

* Variedade de itens e perigos:
* * Queijo Dourado: vale mais pontos e enche a fome toda.
* * Queijo Estragado / Ratoeira: armadilhas no mapa que dão dano ou lentidão.
* * Pimenta / Café: boost temporário de velocidade e aumento do raio de visão!

## Etapa 3 — "Game Feel" / Polimento (faz o jogo parecer completo)
* Efeitos sonoros e música (rl.InitAudioDevice, rl.LoadSound): mordida no queijo, miado de alerta quando o gato avista o rato, dano e música de fundo.
* Feedback visual ("juice"):
* * Rato piscando durante a invencibilidade + leve screen shake na câmera ao levar dano;
* * Textos flutuantes (+10, +FOME) subindo e sumindo ao coletar queijo;
* * Bússola / seta discreta na borda do raio de visão apontando para o queijo mais próximo quando restarem poucos itens no mapa;
* * Ranking local (High Score) salvo junto no JSON.