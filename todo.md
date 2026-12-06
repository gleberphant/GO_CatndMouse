# todo
[x] implementar camera
[x] implementar movimento
[x] implementar acoes : .1. pegar itens/queijo .2. morrer se tocar no  inimigo/gato
[x] passar pontuação entre uma fase e outra
[x] implementar vidas;
[x] implementar barra de fome; qndo anda o rato passa fome
[x] implementar inteligencia inimigos: descansando, patrulhando e perseguindo
[] desenhar sprite ao inves de geometricos
[] desenhar mapa
[] carregar mapa de arquivo



# gameplay

voce controla um rato que precisa comer queijo e fugir dos gatos;
quando o rato anda ele fica com fome;
quando come ele recupera fome e ganha pontos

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
* Rato piscando durante a invencibilidade + leve screen shake na câmera ao levar dano;
* Textos flutuantes (+10, +FOME) subindo e sumindo ao coletar queijo;
* Bússola / seta discreta na borda do raio de visão apontando para o queijo mais próximo quando restarem poucos itens no mapa;
* Ranking local (High Score) salvo junto no JSON.