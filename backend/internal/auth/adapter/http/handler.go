package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/small-engineer/go-page/web/internal/auth/usecase"
)

type Handler struct {
	signup usecase.SignupSvc
	login  usecase.LoginSvc
}

func NewHandler(r *gin.Engine, signup usecase.SignupSvc, login usecase.LoginSvc) {
	h := &Handler{
		signup: signup,
		login:  login,
	}

	g := r.Group("/api/auth")
	g.POST("/signup/request", h.signupRequest)
	g.POST("/signup/complete", h.signupComplete)
	g.POST("/login", h.loginExec)
}

type signupRequestReq struct {
	Email string `json:"email"`
}

type signupRequestRes struct {
	Message string `json:"message"`
}

// signupRequest godoc
// @Summary      サインアップ用確認メール送信
// @Description  指定されたメールアドレス宛に、ユーザー登録用の確認メールを送信します。
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      signupRequestReq  true  "サインアップ確認メール送信リクエスト"
// @Success      200   {object}  signupRequestRes          "確認メール送信に成功"
// @Failure      400   {object}  map[string]string         "リクエスト不正（JSON 形式エラーなど）"
// @Failure      409   {object}  map[string]string         "既に有効なユーザーとして登録済みのメールアドレス"
// @Failure      500   {object}  map[string]string         "サーバ内部エラー"
// @Router       /auth/signup/request [post]
func (h *Handler) signupRequest(c *gin.Context) {
	var req signupRequestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	ctx := c.Request.Context()
	err := h.signup.Request(ctx, req.Email)
	if err != nil {
		if err == usecase.ErrEmailExists {
			c.JSON(http.StatusConflict, gin.H{"error": "email_exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	res := signupRequestRes{
		Message: "verification_mail_sent",
	}
	c.JSON(http.StatusOK, res)
}

type signupCompleteReq struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type authUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type signupCompleteRes struct {
	User  authUser `json:"user"`
	Token string   `json:"token"`
}

// signupComplete godoc
// @Summary      サインアップ完了
// @Description  確認メールに含まれるトークンと、ユーザー名・パスワードを指定してユーザー登録を完了します。
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      signupCompleteReq  true  "サインアップ完了リクエスト"
// @Success      200   {object}  signupCompleteRes         "サインアップ完了および JWT 発行に成功"
// @Failure      400   {object}  map[string]string         "トークン無効・期限切れなどの入力エラー"
// @Failure      409   {object}  map[string]string         "既に使用されているユーザー名"
// @Failure      500   {object}  map[string]string         "サーバ内部エラー"
// @Router       /auth/signup/complete [post]
func (h *Handler) signupComplete(c *gin.Context) {
	var req signupCompleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	ctx := c.Request.Context()
	u, tok, err := h.signup.Complete(ctx, req.Token, req.Username, req.Password)
	if err != nil {
		if err == usecase.ErrTokenInvalid {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_token"})
			return
		}
		if err == usecase.ErrTokenExpired {
			c.JSON(http.StatusBadRequest, gin.H{"error": "expired_token"})
			return
		}
		if err == usecase.ErrUserExists {
			c.JSON(http.StatusConflict, gin.H{"error": "username_exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	res := signupCompleteRes{
		User: authUser{
			ID:    string(u.ID),
			Name:  u.Name,
			Email: u.Email,
		},
		Token: tok,
	}
	c.JSON(http.StatusOK, res)
}

type loginReq struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type loginRes struct {
	User  authUser `json:"user"`
	Token string   `json:"token"`
}

// loginExec godoc
// @Summary      ログイン
// @Description  ユーザー名またはメールアドレスとパスワードを指定してログインし、JWT を発行します。
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      loginReq  true  "ログインリクエスト"
// @Success      200   {object}  loginRes          "ログイン成功および JWT 発行"
// @Failure      400   {object}  map[string]string "リクエスト不正（JSON 形式エラーなど）"
// @Failure      401   {object}  map[string]string "認証失敗（ログイン情報が誤っている場合）"
// @Failure      500   {object}  map[string]string "サーバ内部エラー"
// @Router       /auth/login [post]
func (h *Handler) loginExec(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	ctx := c.Request.Context()
	u, tok, err := h.login.Login(ctx, req.Login, req.Password)
	if err != nil {
		if err == usecase.ErrInvalidCred {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	res := loginRes{
		User: authUser{
			ID:    string(u.ID),
			Name:  u.Name,
			Email: u.Email,
		},
		Token: tok,
	}
	c.JSON(http.StatusOK, res)
}
