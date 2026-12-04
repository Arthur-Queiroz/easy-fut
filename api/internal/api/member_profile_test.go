package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMemberProfileShowsOnlyPublicData(t *testing.T) {
	s, raw := apiTestServer(t)
	viewer := insertUser(t, raw, "member", "player", "viewer@example.invalid", "senha-de-teste-1")
	member := insertUser(t, raw, "member", "admin", "member@example.invalid", "senha-de-teste-1")
	guest := insertUser(t, raw, "guest", "player", "", "")

	path := "/api/users/" + member + "/profile"
	if rec := sessionRequest(t, s, "GET", path, "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", rec.Code)
	}
	rec := sessionRequest(t, s, "GET", path, "", viewer)
	if rec.Code != http.StatusOK {
		t.Fatalf("perfil de membro: %d %s", rec.Code, rec.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"id", "name", "avatar_color", "avatar_url", "role", "created_at", "stats"} {
		if _, ok := data[key]; !ok {
			t.Errorf("campo público %q ausente", key)
		}
	}
	for _, key := range []string{"email", "phone", "status", "inactive_reason", "delinquent", "last_payment_at", "session_version"} {
		if _, ok := data[key]; ok {
			t.Errorf("campo privado %q exposto", key)
		}
	}
	if data["id"] != member {
		t.Errorf("id: %v", data["id"])
	}
	stats, ok := data["stats"].(map[string]any)
	if !ok || stats["matches_played"] != float64(0) || stats["top_scorer_count"] != float64(0) || stats["worst_count"] != float64(0) {
		t.Errorf("estatísticas: %v", data["stats"])
	}
	if rec := sessionRequest(t, s, "GET", "/api/users/"+guest+"/profile", "", viewer); rec.Code != http.StatusNotFound {
		t.Errorf("perfil avulso: %d", rec.Code)
	}
	if rec := sessionRequest(t, s, "GET", "/api/users/not-a-uuid/profile", "", viewer); rec.Code != http.StatusBadRequest {
		t.Errorf("id inválido: %d", rec.Code)
	}
}

func TestListActivePlayersShowsOnlyActiveMembersAndPublicData(t *testing.T) {
	s, raw := apiTestServer(t)
	viewer := insertUser(t, raw, "member", "player", "viewer@players.invalid", "senha-de-teste-1")
	activeAdmin := insertUser(t, raw, "member", "admin", "admin@players.invalid", "senha-de-teste-1")
	inactive := insertUser(t, raw, "member", "player", "inactive@players.invalid", "senha-de-teste-1")
	archived := insertUser(t, raw, "member", "player", "archived@players.invalid", "senha-de-teste-1")
	guest := insertUser(t, raw, "guest", "player", "", "")

	if _, err := raw.Exec(t.Context(), `update users set status = 'inactive' where id = $1`, inactive); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(t.Context(), `update users set status = 'archived' where id = $1`, archived); err != nil {
		t.Fatal(err)
	}

	if rec := sessionRequest(t, s, "GET", "/api/players", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", rec.Code)
	}
	if rec := sessionRequest(t, s, "GET", "/api/players", "", inactive); rec.Code != http.StatusForbidden {
		t.Fatalf("inativo deveria receber 403, veio %d", rec.Code)
	}

	rec := sessionRequest(t, s, "GET", "/api/players", "", viewer)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/players: %d %s", rec.Code, rec.Body.String())
	}

	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, item := range list {
		id, _ := item["id"].(string)
		ids[id] = true
		for _, privateKey := range []string{"email", "phone", "status", "inactive_reason", "delinquent", "last_payment_at"} {
			if _, ok := item[privateKey]; ok {
				t.Errorf("campo privado %q exposto em /api/players", privateKey)
			}
		}
	}
	if !ids[viewer] || !ids[activeAdmin] {
		t.Fatalf("mensalistas ativos ausentes: %v", ids)
	}
	for _, excluded := range []string{inactive, archived, guest} {
		if ids[excluded] {
			t.Errorf("usuário %s não deveria aparecer em /api/players", excluded)
		}
	}
}
