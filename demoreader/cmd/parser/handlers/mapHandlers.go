package handlers

import (
	"log"

	"github.com/WelintonJunior/yangcs/cmd/parser/context"
	"github.com/WelintonJunior/yangcs/domain"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
)

type MapHandler struct{}

func NewMapHandler() *MapHandler {
	return &MapHandler{}
}

func (h *MapHandler) RegisterMapHandlers(
	p dem.Parser,
	match *context.MatchContext,
) {

	p.RegisterEventHandler(func(e events.RoundStart) {
		mapName := p.Header().MapName

		// Cria uma nova instância de Maps se não existir
		if _, exists := match.Map[mapName]; !exists {
			log.Printf("Criando novo mapa: %s", mapName)
			match.Map[mapName] = &domain.Maps{
				MapName:  mapName,
				MapIndex: len(match.Map),
			}
		}
	})

	p.RegisterEventHandler(func(e events.MatchStart) {
		// Dados adicionais do mapa quando a partida começa
		// Os nomes dos times serão populados pelo MatchHandler
		log.Printf("MatchStart - Total de mapas registrados: %d", len(match.Map))
	})

	// Ao final do mapa temos o placar e dados definitivos.
	p.RegisterEventHandler(func(e events.RoundEndOfficial) {
		mapName := p.Header().MapName
		log.Printf("RoundEndOfficial - Mapa: %s", mapName)

		if currentMap, exists := match.Map[mapName]; exists {
			ct := p.GameState().TeamCounterTerrorists()
			t := p.GameState().TeamTerrorists()

			currentMap.Score1 = ct.Score()
			currentMap.Score2 = t.Score()
			currentMap.RoundsPlayed = ct.Score() + t.Score()

			if ct.Score() > t.Score() {
				currentMap.WinnerSide = "CT"
				currentMap.WinnerName = ct.ClanName()
			} else {
				currentMap.WinnerSide = "T"
				currentMap.WinnerName = t.ClanName()
			}

			log.Printf("Mapa %s finalizado - Placar: %d-%d, Winner: %s (%s)", 
				mapName, currentMap.Score1, currentMap.Score2, currentMap.WinnerName, currentMap.WinnerSide)
		} else {
			log.Printf("AVISO: RoundEndOfficial disparado mas mapa %s não foi encontrado em match.Map", mapName)
		}
	})
}
