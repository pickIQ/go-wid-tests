package poker_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	poker "go-wid-tests/http-server"
)

func TestRecordingWinsAndRetrievingThem(t *testing.T) {
	database, err := os.CreateTemp(t.TempDir(), "db")
	if err != nil {
		t.Fatalf("could not create temp file %v", err)
	}
	defer database.Close()

	store, err := poker.NewFileSystemPlayerStore(database)
	if err != nil {
		t.Fatalf("problem creating file system player store, %v", err)
	}

	server := mustMakePlayerServer(t, store, dummyGame)
	player := "Pepper"

	server.ServeHTTP(httptest.NewRecorder(), newPostWinRequest(player))
	server.ServeHTTP(httptest.NewRecorder(), newPostWinRequest(player))
	server.ServeHTTP(httptest.NewRecorder(), newPostWinRequest(player))

	t.Run("get score", func(t *testing.T) {
		response := httptest.NewRecorder()
		server.ServeHTTP(response, newGetScoreRequest(player))
		assertStatus(t, response, http.StatusOK)

		assertResponseBody(t, response.Body.String(), "3")
	})

	t.Run("get league", func(t *testing.T) {
		response := httptest.NewRecorder()
		server.ServeHTTP(response, newLeagueRequest())
		assertStatus(t, response, http.StatusOK)

		got := getLeagueFromResponse(t, response.Body)
		want := []poker.Player{
			{"Pepper", 3},
		}
		poker.AssertLeague(t, got, want)
	})
}
