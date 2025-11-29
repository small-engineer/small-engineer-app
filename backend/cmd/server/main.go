package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	authhttp "github.com/small-engineer/go-page/web/internal/auth/adapter/http"
	authjwt "github.com/small-engineer/go-page/web/internal/auth/adapter/jwt"
	authmail "github.com/small-engineer/go-page/web/internal/auth/adapter/mail"
	authrepo "github.com/small-engineer/go-page/web/internal/auth/adapter/repo"
	authusecase "github.com/small-engineer/go-page/web/internal/auth/usecase"

	_ "github.com/small-engineer/go-page/web/internal/docs"

	_ "github.com/go-sql-driver/mysql"
)

const devEnvFile = ".env.dev"

func loadDevEnv() {
	f, err := os.Open(devEnvFile)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		if ln == "" {
			continue
		}
		if strings.HasPrefix(ln, "#") {
			continue
		}
		if strings.HasPrefix(ln, "export ") {
			ln = strings.TrimSpace(ln[len("export "):])
		}
		i := strings.IndexByte(ln, '=')
		if i <= 0 {
			continue
		}
		k := strings.TrimSpace(ln[:i])
		v := strings.TrimSpace(ln[i+1:])
		if k == "" {
			continue
		}
		if os.Getenv(k) != "" {
			continue
		}
		os.Setenv(k, v)
	}
}

func getenv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("env %s is not set", k)
	}
	return v
}

func newDB() (*sql.DB, error) {
	host := getenv("DB_HOST")
	port := getenv("DB_PORT")
	user := getenv("DB_USER")
	pass := getenv("DB_PASSWORD")
	name := getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci", user, pass, host, port, name)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

// @title           認証 API
// @version         1.0
// @description     開発中
// @BasePath        /api
func main() {
	loadDevEnv()

	db, err := newDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ur := authrepo.NewUserRepo(db)
	er := authrepo.NewEmailVerificationRepo(db)

	jwtSecret := getenv("JWT_SECRET")
	verifyBase := getenv("VERIFY_BASE_URL")

	tokSvc := authjwt.NewJWTTokenSvc(jwtSecret, 24*time.Hour)
	mailer := authmail.NewSESMailer()

	signupSvc := authusecase.NewSignupSvc(ur, er, tokSvc, mailer, verifyBase)
	loginSvc := authusecase.NewLoginSvc(ur, tokSvc)

	r := gin.Default()

	c := cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "https://small-engineer.net"},
		AllowMethods:     []string{"POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	r.Use(cors.New(c))

	authhttp.NewHandler(r, signupSvc, loginSvc)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	addr := ":8080"
	log.Printf("start server on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
