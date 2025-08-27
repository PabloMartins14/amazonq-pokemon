Guia de Funcionamento de um Jogo Pokémon
Este documento descreve a mecânica e o fluxo de um jogo de videogame no estilo clássico da franquia Pokémon, ideal para ser usado como base de conhecimento para o desenvolvimento de um sistema similar.
1. Introdução: O Objetivo do Jogo
O jogador assume o papel de um Treinador Pokémon, um jovem que parte em uma jornada para explorar o mundo, capturar criaturas chamadas Pokémon e treiná-las para competir em batalhas. O objetivo final é se tornar o Campeão da Liga Pokémon, derrotando os treinadores mais fortes da região.
2. O Mundo Pokémon: Exploração e Descoberta
O jogo se passa em um mundo dividido em cidades, rotas e áreas selvagens.
Cidades: São centros seguros onde o jogador pode curar seus Pokémon em um Centro Pokémon, comprar itens em um Poké Mart e interagir com NPCs (personagens não jogáveis) para obter informações e missões.
Rotas: Conectam as cidades. Nestas áreas, o jogador enfrenta outros treinadores e encontra Pokémon selvagens.
Áreas Selvagens (Grama Alta, Cavernas, Água): É aqui que os Pokémon selvagens aparecem. Andar por esses locais aciona encontros aleatórios que iniciam uma batalha.
3. Capturando Pokémon
Quando um Pokémon selvagem aparece, o jogador tem a opção de capturá-lo.
Enfraquecer o Pokémon: O jogador deve usar seus próprios Pokémon para batalhar e reduzir os Pontos de Vida (HP) do adversário. Quanto menor o HP, maior a chance de captura.
Usar uma Poké Bola: O jogador seleciona uma Poké Bola de seu inventário e a arremessa. A bola tentará capturar o Pokémon.
Chance de Sucesso: A probabilidade de captura depende de vários fatores:
O HP atual do Pokémon selvagem (quanto menor, melhor).
O tipo de Poké Bola usada (ex: Great Balls são melhores que Poké Balls).
Se o Pokémon selvagem está sofrendo de um status negativo (como dormindo ou paralisado).
A "taxa de captura" intrínseca da espécie do Pokémon.
Uma vez capturado, o Pokémon é adicionado à equipe do jogador (se houver espaço) ou enviado para um sistema de armazenamento digital chamado PC Box.
4. Batalhas Pokémon
As batalhas são o coração do jogo e funcionam em um sistema de turnos.
Início da Batalha: Cada treinador envia seu primeiro Pokémon.
Turnos: A cada turno, o jogador escolhe uma de quatro ações:
Lutar: Escolher um dos quatro movimentos (ataques ou habilidades) que seu Pokémon conhece.
Bolsa: Usar um item, como uma poção para curar HP.
Pokémon: Trocar o Pokémon ativo por outro da sua equipe.
Fugir: Tentar escapar da batalha (só funciona contra Pokémon selvagens).
Velocidade e Ordem: Geralmente, o Pokémon com o atributo de Velocidade mais alto ataca primeiro.
Tipos e Fraquezas: Cada Pokémon e cada movimento possui um ou dois tipos (ex: Fogo, Água, Grama). Existe uma tabela de fraquezas e resistências:
Um ataque do tipo Água causa dano super efetivo em um Pokémon do tipo Fogo.
Um ataque do tipo Grama causa pouco dano em um Pokémon do tipo Fogo.
Fim da Batalha: A batalha termina quando todos os Pokémon de um dos treinadores perdem todo o seu HP e "desmaiam".
Experiência (EXP): Ao vencer, os Pokémon do jogador que participaram da batalha ganham pontos de experiência. Ao acumular EXP suficiente, eles sobem de nível, melhorando seus atributos e, eventualmente, aprendendo novos movimentos ou evoluindo para uma nova forma.
5. Ginásios e a Liga Pokémon
A progressão principal do jogo é linear e baseada em desafios.
Líderes de Ginásio: Em cidades específicas, existem Ginásios Pokémon, cada um com um Líder especializado em um tipo de Pokémon. O jogador deve derrotá-los para ganhar uma Insígnia.
Insígnias: São necessárias 8 insígnias para se qualificar para a Liga Pokémon. Elas também permitem que o jogador controle Pokémon de níveis mais altos e use habilidades especiais fora de batalha.
Liga Pokémon: Com as 8 insígnias, o jogador pode desafiar a Elite dos Quatro e, finalmente, o Campeão atual da região em uma série de batalhas consecutivas. Ao vencer, o jogador se torna o novo Campeão.
6. Estrutura de Dados (Exemplos)
Para um sistema de IA entender a lógica, as entidades principais podem ser representadas da seguinte forma:
Pokémon
{
  "id": 25,
  "name": "Pikachu",
  "level": 12,
  "hp_current": 35,
  "hp_max": 35,
  "types": ["Elétrico"],
  "stats": {
    "attack": 55,
    "defense": 40,
    "speed": 90
  },
  "moves": [
    "Choque do Trovão",
    "Ataque Rápido",
    "Rosnar"
  ],
  "experience_points": 1250
}
Movimento (Ataque)
{
  "name": "Choque do Trovão",
  "type": "Elétrico",
  "power": 40,
  "accuracy": 100,
  "category": "special",
  "effect": "10% de chance de paralisar o alvo"
}
Treinador (Jogador)
{
  "name": "Ash",
  "pokemon_party": [
    { "pokemon_id": 25 },
    { "pokemon_id": 4 }
  ],
  "inventory": [
    { "item_name": "Poké Bola", "quantity": 12 },
    { "item_name": "Poção", "quantity": 5 }
  ],
  "badges": ["Rocha", "Cascata"]
}