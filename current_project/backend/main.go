package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schema string

type server struct{ db *sql.DB }

type product struct {
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	Brand        string            `json:"brand"`
	Type         string            `json:"type"`
	Subtype      string            `json:"subtype"`
	URL          string            `json:"url"`
	Color        string            `json:"color"`
	Scent        string            `json:"scent"`
	Barcode      string            `json:"barcode"`
	Ingredients  string            `json:"ingredients"`
	Notes        string            `json:"notes"`
	Status       string            `json:"status"`
	Rating       int               `json:"rating"`
	ClaimedHours float64           `json:"claimedHours"`
	Details      map[string]string `json:"details"`
	// read only, filled in from other tables
	PhotoIDs  []int64 `json:"photoIds"`
	AvgHours  float64 `json:"avgHours"`
	WearCount int     `json:"wearCount"`
}

const selectProducts = `
SELECT p.id, p.name, p.brand, p.type, p.subtype, p.url, p.color, p.scent, p.barcode, p.ingredients,
       p.notes, p.status, p.rating, p.claimed_hours, p.details,
       COALESCE((SELECT json_agg(id ORDER BY id) FROM photos WHERE product_id = p.id), '[]'),
       COALESCE((SELECT AVG(hours_lasted) FROM wear_logs WHERE product_id = p.id), 0),
       (SELECT COUNT(*) FROM wear_logs WHERE product_id = p.id)
FROM products p`

func (s *server) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	rows, err := s.db.QueryContext(r.Context(), selectProducts+`
		WHERE p.user_id = $2 AND ($1 = '' OR strpos(lower(concat_ws(' ', p.name, p.brand, p.type, p.color,
		      p.scent, p.notes, p.ingredients, p.details::text, p.subtype)), lower($1)) > 0)
		ORDER BY p.created_at DESC, p.id DESC`, q, userID(r))
	if err != nil {
		fail(w, err)
		return
	}
	defer rows.Close()

	out := []product{}
	for rows.Next() {
		var p product
		var details, photos []byte
		if err := rows.Scan(&p.ID, &p.Name, &p.Brand, &p.Type, &p.Subtype, &p.URL, &p.Color, &p.Scent, &p.Barcode,
			&p.Ingredients, &p.Notes, &p.Status, &p.Rating, &p.ClaimedHours, &details,
			&photos, &p.AvgHours, &p.WearCount); err != nil {
			fail(w, err)
			return
		}
		if err := errors.Join(json.Unmarshal(details, &p.Details), json.Unmarshal(photos, &p.PhotoIDs)); err != nil {
			fail(w, err)
			return
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// saveProduct handles both creating (no id) and replacing (with id).
func (s *server) saveProduct(w http.ResponseWriter, r *http.Request) {
	var p product
	if !decode(w, r, &p) {
		return
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || p.Rating < 0 || p.Rating > 5 || p.ClaimedHours < 0 {
		http.Error(w, "need a name, a rating from 0 to 5 and hours of 0 or more", http.StatusBadRequest)
		return
	}
	p.URL = strings.TrimSpace(p.URL)
	if p.URL != "" && !isWebLink(p.URL) {
		http.Error(w, "the link must start with http:// or https://", http.StatusBadRequest)
		return
	}
	if p.Status != "want" {
		p.Status = "have"
	}
	if p.Details == nil {
		p.Details = map[string]string{}
	}
	details, _ := json.Marshal(p.Details)
	args := []any{p.Name, p.Brand, p.Type, p.Color, p.Scent, p.Barcode, p.Ingredients,
		p.Notes, p.Status, p.Rating, p.ClaimedHours, string(details),
		p.Subtype, p.URL, userID(r)}

	query := `INSERT INTO products (name, brand, type, color, scent, barcode, ingredients,
		notes, status, rating, claimed_hours, details, subtype, url, user_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) RETURNING id`
	status := http.StatusCreated
	if r.Method == http.MethodPut {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		query = `UPDATE products SET name=$1, brand=$2, type=$3, color=$4, scent=$5, barcode=$6,
			ingredients=$7, notes=$8, status=$9, rating=$10, claimed_hours=$11, details=$12,
			subtype=$13, url=$14 WHERE user_id=$15 AND id=$16 RETURNING id`
		args = append(args, id)
		status = http.StatusOK
	}
	var id int64
	if err := s.db.QueryRowContext(r.Context(), query, args...).Scan(&id); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, status, map[string]int64{"id": id})
}

func isWebLink(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// owns reports whether the product belongs to the signed in user, and answers 404 if not.
func (s *server) owns(w http.ResponseWriter, r *http.Request, productID int64) bool {
	var one int
	if err := s.db.QueryRowContext(r.Context(), `SELECT 1 FROM products WHERE id=$1 AND user_id=$2`,
		productID, userID(r)).Scan(&one); err != nil {
		fail(w, err)
		return false
	}
	return true
}

// remove deletes one row. The query must be a constant that takes the row id
// and the user id, never user input.
func (s *server) remove(query string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		res, err := s.db.ExecContext(r.Context(), query, id, userID(r))
		if err != nil {
			fail(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

const maxPhoto = 5 << 20

func (s *server) addPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !s.owns(w, r, id) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPhoto+1<<16)
	file, _, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "attach an image under 5 MB", http.StatusBadRequest)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		fail(w, err)
		return
	}
	// trust the bytes, not the file name
	kind := http.DetectContentType(data)
	switch kind {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		http.Error(w, "use a JPEG, PNG, WebP or GIF (iPhone HEIC is not supported)", http.StatusBadRequest)
		return
	}
	if _, err := s.db.ExecContext(r.Context(),
		`INSERT INTO photos (product_id, content_type, data) VALUES ($1,$2,$3)`, id, kind, data); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *server) getPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var kind string
	var data []byte
	err := s.db.QueryRowContext(r.Context(), `SELECT f.content_type, f.data FROM photos f
		JOIN products p ON p.id = f.product_id WHERE f.id=$1 AND p.user_id=$2`, id, userID(r)).Scan(&kind, &data)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Write(data)
}

func (s *server) addWear(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !s.owns(w, r, id) {
		return
	}
	var in struct {
		Hours float64 `json:"hours"`
		Note  string  `json:"note"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Hours < 0 {
		http.Error(w, "hours must be 0 or more", http.StatusBadRequest)
		return
	}
	if _, err := s.db.ExecContext(r.Context(),
		`INSERT INTO wear_logs (product_id, hours_lasted, note) VALUES ($1,$2,$3)`, id, in.Hours, in.Note); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

type look struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	ProductIDs  []int64 `json:"productIds"` // in the order they are applied
}

func (s *server) listLooks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT l.id, l.name, l.description,
		  COALESCE((SELECT json_agg(product_id ORDER BY step) FROM look_products WHERE look_id = l.id), '[]')
		FROM looks l WHERE l.user_id = $1 ORDER BY l.id DESC`, userID(r))
	if err != nil {
		fail(w, err)
		return
	}
	defer rows.Close()
	out := []look{}
	for rows.Next() {
		var l look
		var ids []byte
		if err := rows.Scan(&l.ID, &l.Name, &l.Description, &ids); err != nil {
			fail(w, err)
			return
		}
		if err := json.Unmarshal(ids, &l.ProductIDs); err != nil {
			fail(w, err)
			return
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) addLook(w http.ResponseWriter, r *http.Request) {
	var l look
	if !decode(w, r, &l) {
		return
	}
	if strings.TrimSpace(l.Name) == "" {
		http.Error(w, "a look needs a name", http.StatusBadRequest)
		return
	}
	for _, pid := range l.ProductIDs {
		if !s.owns(w, r, pid) {
			return
		}
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback()
	if err := tx.QueryRow(`INSERT INTO looks (name, description, user_id) VALUES ($1,$2,$3) RETURNING id`,
		l.Name, l.Description, userID(r)).Scan(&l.ID); err != nil {
		fail(w, err)
		return
	}
	for step, pid := range l.ProductIDs {
		if _, err := tx.Exec(`INSERT INTO look_products (look_id, product_id, step) VALUES ($1,$2,$3)`,
			l.ID, pid, step+1); err != nil {
			fail(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, l)
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write response:", err)
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return 0, false
	}
	return id, true
}

// fail logs the real error and keeps database details away from the browser.
func fail(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "something went wrong, check the api logs", http.StatusInternalServerError)
}

// requireHeader stops other websites from making changes (or spending your AI
// credit) through your browser: they cannot send this header cross-origin.
func requireHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Makeup-App") != "1" {
			http.Error(w, "missing X-Makeup-App header", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /api/register", s.register)
	m.HandleFunc("POST /api/login", s.login)
	m.HandleFunc("POST /api/logout", s.logout)

	// everything below needs a login
	private := func(pattern string, h http.HandlerFunc) { m.HandleFunc(pattern, s.signedIn(h)) }
	private("GET /api/me", s.me)
	private("GET /api/products", s.listProducts)
	private("POST /api/products", s.saveProduct)
	private("PUT /api/products/{id}", s.saveProduct)
	private("DELETE /api/products/{id}", s.remove(`DELETE FROM products WHERE id=$1 AND user_id=$2`))
	private("POST /api/products/{id}/photos", s.addPhoto)
	private("GET /api/photos/{id}", s.getPhoto)
	private("DELETE /api/photos/{id}", s.remove(`DELETE FROM photos WHERE id=$1
		AND product_id IN (SELECT id FROM products WHERE user_id=$2)`))
	private("POST /api/products/{id}/wears", s.addWear)
	private("GET /api/looks", s.listLooks)
	private("POST /api/looks", s.addLook)
	private("DELETE /api/looks/{id}", s.remove(`DELETE FROM looks WHERE id=$1 AND user_id=$2`))
	private("GET /api/lookup/database", lookupDatabase)
	private("POST /api/lookup/ai", lookupAI)
	return requireHeader(m)
}

// openDB waits for the database, then creates any missing tables.
func openDB(url string) (*sql.DB, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	for i := 0; i < 30; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// the lock lets several api containers start at once
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(727)`); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(schema); err != nil {
		return nil, err
	}
	return db, tx.Commit()
}

func main() {
	db, err := openDB(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("database: ", err)
	}
	s := &server{db}
	srv := &http.Server{Addr: ":8080", Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	log.Println("api listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
