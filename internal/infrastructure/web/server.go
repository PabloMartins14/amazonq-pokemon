package web

import (
	"fmt"
	"net/http"
	"pokemon-game/internal/interfaces/handlers"
)

type Server struct {
	gameHandler *handlers.GameHandler
}

func NewServer(gameHandler *handlers.GameHandler) *Server {
	return &Server{
		gameHandler: gameHandler,
	}
}

func (s *Server) Start(port string) error {
	http.HandleFunc("/", s.serveGame)
	http.HandleFunc("/team", s.serveTeamPage)
	http.HandleFunc("/battle", s.serveBattlePage)
	http.HandleFunc("/api/move", s.gameHandler.HandleMove)
	http.HandleFunc("/api/battle", s.gameHandler.HandleBattle)
	http.HandleFunc("/api/status", s.gameHandler.HandleStatus)
	http.HandleFunc("/api/team", s.gameHandler.HandleTeam)
	http.HandleFunc("/api/team/manage", s.gameHandler.HandleTeamManagement)
	
	fmt.Printf("Pokemon Game running at http://localhost%s\n", port)
	return http.ListenAndServe(port, nil)
}

func (s *Server) serveGame(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Pokemon Game</title>
    <style>
        * { box-sizing: border-box; }
        body { font-family: Arial, sans-serif; margin: 0; height: 100vh; display: flex; overflow: hidden; }
        .sidebar { width: 200px; background: #f5f5f5; padding: 10px; display: flex; flex-direction: column; }
        .main-content { flex: 1; display: flex; flex-direction: column; padding: 10px; min-width: 0; }
        .header { flex-shrink: 0; margin-bottom: 10px; }
        .game-area { flex: 1; display: flex; flex-direction: column; min-height: 0; overflow: hidden; }
        .map { display: grid; grid-template-columns: repeat(40, 1fr); gap: 1px; width: calc(100vw - 220px); height: calc(100vh - 200px); }
        .tile { aspect-ratio: 1; border: 1px solid #333; display: flex; align-items: center; justify-content: center; font-weight: bold; font-size: 12px; }
        .player { display: flex; align-items: center; justify-content: center; }
        .grass { background-color: #90EE90; }
        .path { background-color: #DDD; }
        .player { background-color: #FF6B6B; color: white; }
        .status { background: #f0f0f0; padding: 8px; border-radius: 5px; font-size: 12px; }
        .battle { background: #FFE4B5; padding: 10px; border-radius: 5px; margin-top: 10px; }
        .controls { flex-shrink: 0; margin-top: 10px; }
        .team-slot { background: white; border: 1px solid #ddd; border-radius: 5px; padding: 8px; margin: 3px 0; text-align: center; font-size: 11px; }
        .team-slot.empty { background: #f9f9f9; color: #999; }
        button { padding: 5px 10px; margin: 2px; font-size: 12px; cursor: pointer; }
        h1 { margin: 0 0 10px 0; font-size: 18px; }
        h2 { margin: 0 0 8px 0; font-size: 14px; }
        h3 { margin: 0 0 5px 0; font-size: 12px; }
    </style>
</head>
<body>
    <div class="sidebar">
        <h2>My Team</h2>
        <div id="team-sidebar" style="flex: 1; overflow-y: auto;"></div>
        <button onclick="window.location.href='/team'">Manage Team</button>
    </div>
    <div class="main-content">
        <div class="header">
            <h1>Pokemon Game</h1>
            <div id="status" class="status"></div>
        </div>
        <div class="game-area">
            <div id="map" class="map"></div>

        </div>
        <div class="controls">
            <button onclick="move('up')">^ Up</button>
            <button onclick="move('down')">v Down</button>
            <button onclick="move('left')">< Left</button>
            <button onclick="move('right')"> > Right</button>
            <button onclick="battle()">X Battle</button>
        </div>
    </div>

    <script>
        function updateGame() {
            fetch('/api/status')
                .then(response => response.json())
                .then(data => {
                    document.getElementById('status').innerHTML = 
                        'Player: ' + data.player.name + ' (' + data.player.x + ',' + data.player.y + ') | ' +
                        'Pokemon: ' + data.pokemon.name + ' Lv.' + data.pokemon.level + ' HP:' + data.pokemon.hp + '/' + data.pokemon.maxhp + ' | ' +
                        'Pokedex: ' + data.caught + '/' + data.seen + ' | Items: ' + data.pokeballs + ' Pokeballs, ' + data.potions + ' Potions';
                    
                    updateMap(data);
                    updateBattle(data);
                    updateTeamSidebar(data);
                });
        }

        function updateMap(data) {
            const map = document.getElementById('map');
            map.innerHTML = '';
            
            for (let y = 0; y < 30; y++) {
                for (let x = 0; x < 40; x++) {
                    const tile = document.createElement('div');
                    tile.className = 'tile';
                    
                    if (x === 19 && y === 14) {
                        tile.className += ' player';
                        tile.textContent = '@';
                    } else if (data.grass.some(g => x >= g.x && x < g.x + g.width && y >= g.y && y < g.y + g.height)) {
                        tile.className += ' grass';
                        tile.textContent = '#';
                    } else {
                        tile.className += ' path';
                        tile.textContent = '.';
                    }
                    
                    map.appendChild(tile);
                }
            }
        }

        function updateBattle(data) {
            if (data.battle) {
                window.location.href = '/battle';
            }
        }

        function updateTeamSidebar(data) {
            const teamDiv = document.getElementById('team-sidebar');
            let html = '';
            
            for (let i = 0; i < 6; i++) {
                if (i < data.team.length) {
                    const pokemon = data.team[i];
                    html += '<div class="team-slot">' +
                        '<strong>' + pokemon.name + '</strong><br>' +
                        'Lv.' + pokemon.level + ' ' + pokemon.type + '<br>' +
                        'HP: ' + pokemon.hp + '/' + pokemon.maxhp +
                        '</div>';
                } else {
                    html += '<div class="team-slot empty">Empty Slot</div>';
                }
            }
            
            teamDiv.innerHTML = html;
        }

        function move(direction) {
            fetch('/api/move?dir=' + direction, {method: 'POST'})
                .then(() => updateGame());
        }

        function battle() {
            fetch('/api/battle', {method: 'POST'})
                .then(() => updateGame());
        }

        function attack(moveIndex) {
            fetch('/api/battle?action=attack&move=' + moveIndex, {method: 'POST'})
                .then(() => updateGame());
        }

        function run() {
            fetch('/api/battle?action=run', {method: 'POST'})
                .then(() => updateGame());
        }

        function capture() {
            fetch('/api/battle?action=capture', {method: 'POST'})
                .then(() => updateGame());
        }

        function usePotion() {
            fetch('/api/battle?action=potion', {method: 'POST'})
                .then(() => updateGame());
        }

        // Keyboard controls
        document.addEventListener('keydown', function(event) {
            switch(event.key) {
                case 'ArrowUp':
                case 'w':
                case 'W':
                    move('up');
                    break;
                case 'ArrowDown':
                case 's':
                case 'S':
                    move('down');
                    break;
                case 'ArrowLeft':
                case 'a':
                case 'A':
                    move('left');
                    break;
                case 'ArrowRight':
                case 'd':
                case 'D':
                    move('right');
                    break;
                case ' ':
                case 'Enter':
                    event.preventDefault();
                    battle();
                    break;
                case '1':
                    attack(0);
                    break;
                case '2':
                    attack(1);
                    break;
                case 'Escape':
                case 'r':
                case 'R':
                    run();
                    break;
                case 'c':
                case 'C':
                    capture();
                    break;
                case 'p':
                case 'P':
                    usePotion();
                    break;
            }
        });

        updateGame();
        setInterval(updateGame, 1000);
    </script>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func (s *Server) serveBattlePage(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Battle - Pokemon Game</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; height: 100vh; display: flex; flex-direction: column; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
        .battle-container { flex: 1; display: flex; flex-direction: column; justify-content: center; align-items: center; color: white; }
        .battle-info { background: rgba(0,0,0,0.7); padding: 30px; border-radius: 15px; text-align: center; margin: 20px; }
        .pokemon-display { display: flex; justify-content: space-between; width: 100%; max-width: 600px; margin: 20px 0; }
        .pokemon { background: rgba(255,255,255,0.1); padding: 20px; border-radius: 10px; flex: 1; margin: 0 10px; }
        .hp-bar { background: #333; height: 20px; border-radius: 10px; margin: 10px 0; overflow: hidden; }
        .hp-fill { background: linear-gradient(90deg, #4CAF50, #8BC34A); height: 100%; transition: width 0.3s; }
        .actions { display: flex; flex-wrap: wrap; gap: 15px; justify-content: center; margin-top: 30px; }
        button { padding: 15px 25px; font-size: 16px; border: none; border-radius: 8px; cursor: pointer; background: #FF6B6B; color: white; transition: all 0.3s; }
        button:hover { background: #FF5252; transform: translateY(-2px); }
        .move-btn { background: #4CAF50; }
        .item-btn { background: #2196F3; }
        .back-btn { background: #666; }
    </style>
</head>
<body>
    <div class="battle-container">
        <div class="battle-info">
            <h1>POKEMON BATTLE!</h1>
            <div class="pokemon-display">
                <div class="pokemon">
                    <h3 id="player-name">Your Pokemon</h3>
                    <div class="hp-bar"><div class="hp-fill" id="player-hp"></div></div>
                    <p id="player-stats">HP: 0/0</p>
                </div>
                <div class="pokemon">
                    <h3 id="wild-name">Wild Pokemon</h3>
                    <div class="hp-bar"><div class="hp-fill" id="wild-hp"></div></div>
                    <p id="wild-stats">HP: 0/0</p>
                </div>
            </div>
            <div class="actions">
                <button class="move-btn" onclick="attack(0)" id="move1">Move 1</button>
                <button class="move-btn" onclick="attack(1)" id="move2">Move 2</button>
                <button class="item-btn" onclick="capture()" id="pokeball">Pokeball</button>
                <button class="item-btn" onclick="usePotion()" id="potion">Potion</button>
                <button class="back-btn" onclick="run()">Run Away</button>
            </div>
        </div>
    </div>
    <script>
        function updateBattle() {
            fetch('/api/status').then(response => response.json()).then(data => {
                if (!data.battle) { window.location.href = '/'; return; }
                document.getElementById('player-name').textContent = data.battle.player.name;
                document.getElementById('wild-name').textContent = data.battle.wild.name;
                document.getElementById('player-hp').style.width = (data.battle.player.hp / data.battle.player.maxhp) * 100 + '%';
                document.getElementById('wild-hp').style.width = (data.battle.wild.hp / data.battle.wild.maxhp) * 100 + '%';
                document.getElementById('player-stats').textContent = 'HP: ' + data.battle.player.hp + '/' + data.battle.player.maxhp;
                document.getElementById('wild-stats').textContent = 'HP: ' + data.battle.wild.hp + '/' + data.battle.wild.maxhp;
                document.getElementById('move1').textContent = '1: ' + data.battle.moves[0];
                document.getElementById('move2').textContent = '2: ' + data.battle.moves[1];
                document.getElementById('pokeball').textContent = 'Pokeball (' + data.pokeballs + ')';
                document.getElementById('potion').textContent = 'Potion (' + data.potions + ')';
            });
        }
        function attack(moveIndex) { fetch('/api/battle?action=attack&move=' + moveIndex, {method: 'POST'}).then(() => updateBattle()); }
        function run() { fetch('/api/battle?action=run', {method: 'POST'}).then(() => window.location.href = '/'); }
        function capture() { fetch('/api/battle?action=capture', {method: 'POST'}).then(() => updateBattle()); }
        function usePotion() { fetch('/api/battle?action=potion', {method: 'POST'}).then(() => updateBattle()); }
        updateBattle(); setInterval(updateBattle, 1000);
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func (s *Server) serveTeamPage(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Team Management - Pokemon Game</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .container { max-width: 1200px; margin: 0 auto; }
        .section { background: #f5f5f5; padding: 20px; margin: 20px 0; border-radius: 10px; }
        .pokemon-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 15px; }
        .pokemon-card { background: white; border: 2px solid #ddd; border-radius: 10px; padding: 15px; text-align: center; cursor: pointer; }
        .pokemon-card:hover { border-color: #007bff; }
        .pokemon-card.selected { border-color: #28a745; background: #e8f5e9; }
        .empty-slot { background: #f9f9f9; color: #999; border-style: dashed; }
        .actions { margin: 20px 0; text-align: center; }
        button { padding: 10px 20px; margin: 5px; font-size: 16px; cursor: pointer; }
        .back-btn { background: #6c757d; color: white; border: none; border-radius: 5px; }
        .action-btn { background: #007bff; color: white; border: none; border-radius: 5px; }
        .action-btn:disabled { background: #ccc; cursor: not-allowed; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Team & Box Management</h1>
        <button class="back-btn" onclick="window.location.href='/'">← Back to Game</button>
        
        <div class="section">
            <h2>My Team (6 slots)</h2>
            <div id="team-grid" class="pokemon-grid"></div>
        </div>
        
        <div class="actions">
            <button id="swap-btn" class="action-btn" onclick="swapPokemon()" disabled>Swap Selected</button>
            <button id="to-box-btn" class="action-btn" onclick="moveToBox()" disabled>Move to Box</button>
            <button id="to-team-btn" class="action-btn" onclick="moveToTeam()" disabled>Move to Team</button>
        </div>
        
        <div class="section">
            <h2>Pokemon Box (Unlimited)</h2>
            <div id="box-grid" class="pokemon-grid"></div>
        </div>
    </div>

    <script>
        let selectedTeam = -1;
        let selectedBox = -1;
        
        function loadTeamData() {
            fetch('/api/team')
                .then(response => response.json())
                .then(data => {
                    updateTeamGrid(data.team);
                    updateBoxGrid(data.box);
                });
        }
        
        function updateTeamGrid(team) {
            const grid = document.getElementById('team-grid');
            let html = '';
            
            for (let i = 0; i < 6; i++) {
                if (i < team.length) {
                    const pokemon = team[i];
                    html += '<div class="pokemon-card" onclick="selectTeam(' + i + ')" id="team-' + i + '">' +
                        '<h3>' + pokemon.name + '</h3>' +
                        '<p>Level ' + pokemon.level + ' ' + pokemon.type + '</p>' +
                        '<p>HP: ' + pokemon.hp + '/' + pokemon.maxhp + '</p>' +
                        '</div>';
                } else {
                    html += '<div class="pokemon-card empty-slot">Empty Slot</div>';
                }
            }
            
            grid.innerHTML = html;
        }
        
        function updateBoxGrid(box) {
            const grid = document.getElementById('box-grid');
            let html = '';
            
            if (box.length === 0) {
                html = '<div class="pokemon-card empty-slot">No Pokemon in Box</div>';
            } else {
                for (let i = 0; i < box.length; i++) {
                    const pokemon = box[i];
                    html += '<div class="pokemon-card" onclick="selectBox(' + i + ')" id="box-' + i + '">' +
                        '<h3>' + pokemon.name + '</h3>' +
                        '<p>Level ' + pokemon.level + ' ' + pokemon.type + '</p>' +
                        '<p>HP: ' + pokemon.hp + '/' + pokemon.maxhp + '</p>' +
                        '</div>';
                }
            }
            
            grid.innerHTML = html;
        }
        
        function selectTeam(index) {
            clearSelections();
            selectedTeam = index;
            document.getElementById('team-' + index).classList.add('selected');
            updateButtons();
        }
        
        function selectBox(index) {
            clearSelections();
            selectedBox = index;
            document.getElementById('box-' + index).classList.add('selected');
            updateButtons();
        }
        
        function clearSelections() {
            document.querySelectorAll('.pokemon-card').forEach(card => {
                card.classList.remove('selected');
            });
            selectedTeam = -1;
            selectedBox = -1;
            updateButtons();
        }
        
        function updateButtons() {
            document.getElementById('swap-btn').disabled = !(selectedTeam >= 0 && selectedBox >= 0);
            document.getElementById('to-box-btn').disabled = selectedTeam < 0;
            document.getElementById('to-team-btn').disabled = selectedBox < 0;
        }
        
        function swapPokemon() {
            if (selectedTeam >= 0 && selectedBox >= 0) {
                fetch('/api/team/manage?action=swap&team=' + selectedTeam + '&box=' + selectedBox, {method: 'POST'})
                    .then(() => {
                        clearSelections();
                        loadTeamData();
                    });
            }
        }
        
        function moveToBox() {
            if (selectedTeam >= 0) {
                fetch('/api/team/manage?action=tobox&team=' + selectedTeam, {method: 'POST'})
                    .then(() => {
                        clearSelections();
                        loadTeamData();
                    });
            }
        }
        
        function moveToTeam() {
            if (selectedBox >= 0) {
                fetch('/api/team/manage?action=toteam&box=' + selectedBox, {method: 'POST'})
                    .then(() => {
                        clearSelections();
                        loadTeamData();
                    });
            }
        }
        
        loadTeamData();
    </script>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}