package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type user struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	Bio          string    `json:"bio"`
	AvatarURL    *string   `json:"avatar_url"`
	CreatedAt    time.Time `json:"created_at"`
}

type post struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	Content     string    `json:"content"`
	Category    string    `json:"category"`
	AuthorID    int64     `json:"author_id"`
	AuthorName  string    `json:"author_name"`
	CreatedAt   time.Time `json:"created_at"`
	PublishedAt time.Time `json:"published_at"`
}

type store struct {
	db     *sql.DB
	mu     sync.RWMutex
	tokens map[string]int64
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

type createPostRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Content  string `json:"content"`
}

func newStore(db *sql.DB) *store {
	return &store{
		db:     db,
		tokens: make(map[string]int64),
	}
}

func main() {
	port := os.Getenv("APP_PORT")
	port = strings.TrimSpace(port)
	port = strings.Trim(port, "\"")
	if port == "" {
		port = "8080"
	}

	db, err := openDB()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err := ensureSchema(db); err != nil {
		panic(err)
	}

	if err := seedSystemData(db); err != nil {
		panic(err)
	}

	store := newStore(db)
	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "bbingyan-backend",
		})
	})

	r.GET("/api/posts", func(c *gin.Context) {
		items, err := store.listPosts()
		if err != nil {
			writeError(c, http.StatusInternalServerError, "failed to load posts")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"items": items,
		})
	})

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", func(c *gin.Context) {
				var req registerRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					writeError(c, http.StatusBadRequest, "invalid request body")
					return
				}

				createdUser, err := store.register(req)
				if err != nil {
					writeError(c, http.StatusBadRequest, err.Error())
					return
				}

				writeSuccess(c, http.StatusCreated, createdUser)
			})

			auth.POST("/login", func(c *gin.Context) {
				var req loginRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					writeError(c, http.StatusBadRequest, "invalid request body")
					return
				}

				token, currentUser, err := store.login(req)
				if err != nil {
					writeError(c, http.StatusUnauthorized, err.Error())
					return
				}

				writeSuccess(c, http.StatusOK, gin.H{
					"access_token": token,
					"token_type":   "Bearer",
					"user":         currentUser,
				})
			})
		}

		authed := v1.Group("")
		authed.Use(authMiddleware(store))
		{
			authed.GET("/me", func(c *gin.Context) {
				currentUser := c.MustGet("currentUser").(*user)
				writeSuccess(c, http.StatusOK, sanitizeUser(currentUser))
			})

			authed.POST("/posts", func(c *gin.Context) {
				var req createPostRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					writeError(c, http.StatusBadRequest, "invalid request body")
					return
				}

				currentUser := c.MustGet("currentUser").(*user)
				createdPost, err := store.createPost(currentUser, req)
				if err != nil {
					writeError(c, http.StatusBadRequest, err.Error())
					return
				}

				writeSuccess(c, http.StatusCreated, createdPost)
			})
		}

		v1.GET("/posts", func(c *gin.Context) {
			items, err := store.listPosts()
			if err != nil {
				writeError(c, http.StatusInternalServerError, "failed to load posts")
				return
			}

			writeSuccess(c, http.StatusOK, gin.H{
				"items":     items,
				"page":      1,
				"page_size": len(items),
				"total":     len(items),
			})
		})
	}

	if err := r.Run(":" + port); err != nil {
		panic(err)
	}
}

func (s *store) register(req registerRequest) (gin.H, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	password := strings.TrimSpace(req.Password)

	if len(username) < 3 {
		return nil, fmt.Errorf("username must be at least 3 characters")
	}
	if !strings.Contains(email, "@") {
		return nil, fmt.Errorf("email format is invalid")
	}
	if len(password) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password")
	}

	createdUser := &user{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user",
		Status:       "active",
		Bio:          "",
		AvatarURL:    nil,
		CreatedAt:    time.Now().UTC(),
	}

	err = s.db.QueryRow(
		`INSERT INTO users (username, email, password_hash, role, status, bio, avatar_url, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		 RETURNING id, created_at`,
		createdUser.Username,
		createdUser.Email,
		createdUser.PasswordHash,
		createdUser.Role,
		createdUser.Status,
		createdUser.Bio,
		createdUser.AvatarURL,
	).Scan(&createdUser.ID, &createdUser.CreatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "users_username_key") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			if strings.Contains(strings.ToLower(err.Error()), "email") {
				return nil, fmt.Errorf("email already exists")
			}
			return nil, fmt.Errorf("username already exists")
		}
		return nil, fmt.Errorf("failed to create user")
	}

	return sanitizeUser(createdUser), nil
}

func (s *store) login(req loginRequest) (string, gin.H, error) {
	account := strings.TrimSpace(strings.ToLower(req.Account))
	password := strings.TrimSpace(req.Password)

	if account == "" || password == "" {
		return "", nil, fmt.Errorf("account and password are required")
	}

	currentUser, err := s.findUserByAccount(account)
	if err != nil {
		return "", nil, fmt.Errorf("failed to load user")
	}
	if currentUser == nil {
		return "", nil, fmt.Errorf("invalid account or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(currentUser.PasswordHash), []byte(password)); err != nil {
		return "", nil, fmt.Errorf("invalid account or password")
	}

	token, err := generateToken()
	if err != nil {
		return "", nil, fmt.Errorf("failed to issue token")
	}

	s.mu.Lock()
	s.tokens[token] = currentUser.ID
	s.mu.Unlock()
	return token, sanitizeUser(currentUser), nil
}

func (s *store) createPost(currentUser *user, req createPostRequest) (gin.H, error) {
	title := strings.TrimSpace(req.Title)
	category := strings.TrimSpace(req.Category)
	content := strings.TrimSpace(req.Content)

	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if content == "" {
		return nil, fmt.Errorf("content is required")
	}
	if category == "" {
		category = "未分类"
	}

	createdAt := time.Now().UTC()
	newPost := post{
		Title:       title,
		Summary:     summarize(content),
		Content:     content,
		Category:    category,
		AuthorID:    currentUser.ID,
		AuthorName:  currentUser.Username,
		CreatedAt:   createdAt,
		PublishedAt: createdAt,
	}

	err := s.db.QueryRow(
		`INSERT INTO posts (author_id, title, category, content, excerpt, status, published_at, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, 'published', $6, $6, $6)
		 RETURNING id`,
		newPost.AuthorID,
		newPost.Title,
		newPost.Category,
		newPost.Content,
		newPost.Summary,
		newPost.CreatedAt,
	).Scan(&newPost.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create post")
	}

	return gin.H{
		"id":           newPost.ID,
		"title":        newPost.Title,
		"summary":      newPost.Summary,
		"content":      newPost.Content,
		"category":     newPost.Category,
		"author_id":    newPost.AuthorID,
		"author_name":  newPost.AuthorName,
		"created_at":   newPost.CreatedAt,
		"published_at": newPost.PublishedAt,
	}, nil
}

func (s *store) listPosts() ([]gin.H, error) {
	rows, err := s.db.Query(
		`SELECT p.id, p.title, COALESCE(p.excerpt, ''), p.content, p.category, p.author_id, u.username, p.created_at, p.published_at
		 FROM posts p
		 JOIN users u ON u.id = p.author_id
		 WHERE p.status = 'published'
		 ORDER BY p.id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]gin.H, 0)
	for rows.Next() {
		var item post
		if err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Summary,
			&item.Content,
			&item.Category,
			&item.AuthorID,
			&item.AuthorName,
			&item.CreatedAt,
			&item.PublishedAt,
		); err != nil {
			return nil, err
		}

		items = append(items, gin.H{
			"id":           item.ID,
			"title":        item.Title,
			"summary":      item.Summary,
			"content":      item.Content,
			"category":     item.Category,
			"author_id":    item.AuthorID,
			"author_name":  item.AuthorName,
			"created_at":   item.CreatedAt,
			"published_at": item.PublishedAt,
		})
	}

	return items, rows.Err()
}

func authMiddleware(store *store) gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := strings.TrimSpace(c.GetHeader("Authorization"))
		if !strings.HasPrefix(strings.ToLower(authorization), "bearer ") {
			writeError(c, http.StatusUnauthorized, "missing bearer token")
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
		if token == authorization {
			token = strings.TrimSpace(strings.TrimPrefix(authorization, "bearer "))
		}

		currentUser, ok := store.userByToken(token)
		if !ok {
			writeError(c, http.StatusUnauthorized, "invalid token")
			c.Abort()
			return
		}

		c.Set("currentUser", currentUser)
		c.Next()
	}
}

func (s *store) userByToken(token string) (*user, bool) {
	s.mu.RLock()
	userID, ok := s.tokens[token]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}

	currentUser, err := s.findUserByID(userID)
	if err != nil || currentUser == nil {
		return nil, false
	}
	return currentUser, true
}

func (s *store) findUserByID(userID int64) (*user, error) {
	row := s.db.QueryRow(
		`SELECT id, username, email, password_hash, role, status, COALESCE(bio, ''), avatar_url, created_at
		 FROM users
		 WHERE id = $1`,
		userID,
	)

	var currentUser user
	if err := row.Scan(
		&currentUser.ID,
		&currentUser.Username,
		&currentUser.Email,
		&currentUser.PasswordHash,
		&currentUser.Role,
		&currentUser.Status,
		&currentUser.Bio,
		&currentUser.AvatarURL,
		&currentUser.CreatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &currentUser, nil
}

func (s *store) findUserByAccount(account string) (*user, error) {
	row := s.db.QueryRow(
		`SELECT id, username, email, password_hash, role, status, COALESCE(bio, ''), avatar_url, created_at
		 FROM users
		 WHERE LOWER(username) = $1 OR LOWER(email) = $1
		 LIMIT 1`,
		account,
	)

	var currentUser user
	if err := row.Scan(
		&currentUser.ID,
		&currentUser.Username,
		&currentUser.Email,
		&currentUser.PasswordHash,
		&currentUser.Role,
		&currentUser.Status,
		&currentUser.Bio,
		&currentUser.AvatarURL,
		&currentUser.CreatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &currentUser, nil
}

func openDB() (*sql.DB, error) {
	host := getEnv("POSTGRES_HOST", "127.0.0.1")
	port := getEnv("POSTGRES_PORT", "5432")
	name := getEnv("POSTGRES_DB", "bbingyan")
	user := getEnv("POSTGRES_USER", "bbingyan")
	password := getEnv("POSTGRES_PASSWORD", "bbingyan_dev_password")
	sslmode := getEnv("POSTGRES_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s",
		host,
		port,
		name,
		user,
		password,
		sslmode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

func ensureSchema(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			username VARCHAR(32) NOT NULL UNIQUE,
			email VARCHAR(128) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			avatar_url VARCHAR(255),
			role VARCHAR(20) NOT NULL DEFAULT 'user',
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			bio VARCHAR(255),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_role ON users(role)`,
		`CREATE INDEX IF NOT EXISTS idx_users_status ON users(status)`,
		`CREATE TABLE IF NOT EXISTS posts (
			id BIGSERIAL PRIMARY KEY,
			author_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
			title VARCHAR(160) NOT NULL,
			category VARCHAR(64) NOT NULL DEFAULT '未分类',
			content TEXT NOT NULL,
			excerpt VARCHAR(255),
			status VARCHAR(20) NOT NULL DEFAULT 'published',
			published_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_author_id ON posts(author_id)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_status ON posts(status)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_posts_published_at ON posts(published_at DESC)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func seedSystemData(db *sql.DB) error {
	var userID int64
	err := db.QueryRow(`SELECT id FROM users WHERE username = 'system' LIMIT 1`).Scan(&userID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if err == sql.ErrNoRows {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte("system-not-for-login"), bcrypt.DefaultCost)
		if hashErr != nil {
			return hashErr
		}

		if scanErr := db.QueryRow(
			`INSERT INTO users (username, email, password_hash, role, status, bio, created_at, updated_at)
			 VALUES ('system', 'system@local', $1, 'admin', 'active', 'system seed user', NOW(), NOW())
			 RETURNING id`,
			string(hash),
		).Scan(&userID); scanErr != nil {
			return scanErr
		}
	}

	var postCount int
	if err := db.QueryRow(`SELECT COUNT(1) FROM posts`).Scan(&postCount); err != nil {
		return err
	}

	if postCount == 0 {
		_, err := db.Exec(
			`INSERT INTO posts (author_id, title, category, content, excerpt, status, published_at, created_at, updated_at)
			 VALUES ($1, '欢迎来到 BBingYan', '公告', '这是最小可运行版本的示例帖子，后续可以从数据库读取。', '这是最小可运行版本的示例帖子。', 'published', NOW(), NOW(), NOW())`,
			userID,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	value = strings.Trim(value, "\"")
	if value == "" {
		return fallback
	}
	return value
}

func sanitizeUser(u *user) gin.H {
	return gin.H{
		"id":         u.ID,
		"username":   u.Username,
		"email":      u.Email,
		"role":       u.Role,
		"status":     u.Status,
		"bio":        u.Bio,
		"avatar_url": u.AvatarURL,
		"created_at": u.CreatedAt,
	}
}

func summarize(content string) string {
	runes := []rune(content)
	if len(runes) <= 60 {
		return content
	}
	return string(runes[:60]) + "..."
}

func generateToken() (string, error) {
	buffer := make([]byte, 24)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

func writeSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{
		"code":    0,
		"message": "ok",
		"data":    data,
	})
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"code":    status,
		"message": message,
	})
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
