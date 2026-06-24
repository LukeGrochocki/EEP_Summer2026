package api

import (
    "database/sql"
    "fmt"
    "github.com/gin-gonic/gin"
    "github.com/lukegrochocki/eep/internal/config"
    "github.com/lukegrochocki/eep/internal/services"
    "net/http"
)

type Server struct {
    Router *gin.Engine
    DB     *sql.DB
    Config *config.Config
    Email  services.EmailSender
}

func NewServer(cfg *config.Config, db *sql.DB, email services.EmailSender) *Server {
    r := gin.Default()
    s := &Server{Router: r, DB: db, Config: cfg, Email: email}

    v1 := r.Group("/api/v1")
    {
        auth := v1.Group("/auth")
        {
            auth.POST("/register", s.handleRegister)
            auth.GET("/verify", s.handleVerifyEmail)
            auth.POST("/login", s.handleLogin)
            auth.POST("/refresh", s.handleRefresh)
            auth.POST("/logout", s.handleLogout)
        }
        users := v1.Group("/users")
        {
            users.GET("/:username", s.handleGetUser)
        }
    }

    // basic health
    r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
    r.GET("/", s.handleIndex)
    r.GET("/register", s.handleRegisterPage)
    r.GET("/login", s.handleLoginPage)
    r.GET("/users/:username", s.handleUserPage)

    return s
}

func (s *Server) handleIndex(c *gin.Context) {
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>EEP Git Hosting</title>
    <style>
        body { font-family: Inter, system-ui, sans-serif; margin: 0; padding: 2rem; background: #f5f7fb; color: #111827; }
        main { max-width: 760px; margin: auto; background: white; border-radius: 20px; padding: 2rem; box-shadow: 0 24px 60px rgba(15, 23, 42, 0.08); }
        h1 { margin-top: 0; }
        ul { padding-left: 1.25rem; }
        a { color: #2563eb; text-decoration: none; }
        a:hover { text-decoration: underline; }
        .badge { display: inline-flex; gap: .5rem; align-items: center; padding: .35rem .75rem; border-radius: 999px; background: #e0f2fe; color: #0369a1; font-size: .9rem; }
        .note { margin-top: 1rem; color: #475569; }
    </style>
</head>
<body>
<main>
    <span class="badge">EEP</span>
    <h1>EEP Git Hosting</h1>
    <p>Self-hosted Git service API. The backend is running and ready for auth, user, and repo flows.</p>
    <h2>Quick links</h2>
    <ul>
        <li><a href="/register">Register</a></li>
        <li><a href="/login">Login</a></li>
        <li><a href="/users/alice">User profile demo</a></li>
        <li><a href="/healthz">Health check</a></li>
    </ul>
    <p class="note">Use the web pages above for UI, or API endpoints under <code>/api/v1</code> directly.</p>
</main>
</body>
</html>`))
}

func (s *Server) handleRegisterPage(c *gin.Context) {
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Register | EEP</title>
    <style>
        body { font-family: Inter, system-ui, sans-serif; margin: 0; padding: 2rem; background: #eff6ff; color: #111827; }
        main { max-width: 560px; margin: auto; background: white; border-radius: 18px; padding: 2rem; box-shadow: 0 20px 40px rgba(15,23,42,.08); }
        label { display: block; margin-top: 1rem; font-weight: 600; }
        input { width: 100%; padding: .75rem; margin-top: .5rem; border: 1px solid #d1d5db; border-radius: 0.75rem; }
        button { margin-top: 1.5rem; width: 100%; padding: .85rem; background: #2563eb; color: white; border: none; border-radius: .75rem; cursor: pointer; }
        button:hover { background: #1d4ed8; }
        .message { margin-top: 1rem; padding: 1rem; border-radius: .75rem; background: #f8fafc; color: #334155; }
        a { color: #2563eb; text-decoration: none; }
    </style>
</head>
<body>
<main>
    <h1>Create an account</h1>
    <form id="register-form">
        <label>Username<input type="text" name="username" required minlength="3" /></label>
        <label>Email<input type="email" name="email" required /></label>
        <label>Display name<input type="text" name="display_name" /></label>
        <label>Password<input type="password" name="password" required minlength="8" /></label>
        <button type="submit">Register</button>
    </form>
    <div id="message" class="message" style="display:none;"></div>
    <p><a href="/">← Back to home</a></p>
</main>
<script>
const form = document.getElementById('register-form');
const message = document.getElementById('message');
form.addEventListener('submit', async (event) => {
  event.preventDefault();
  const data = {
    username: form.username.value,
    email: form.email.value,
    display_name: form.display_name.value,
    password: form.password.value,
  };
  const res = await fetch('/api/v1/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  const body = await res.json();
  message.style.display = 'block';
  message.textContent = body.message || body.error || 'Unknown response';
});
</script>
</body>
</html>`))
}

func (s *Server) handleLoginPage(c *gin.Context) {
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Login | EEP</title>
    <style>
        body { font-family: Inter, system-ui, sans-serif; margin: 0; padding: 2rem; background: #eff6ff; color: #111827; }
        main { max-width: 560px; margin: auto; background: white; border-radius: 18px; padding: 2rem; box-shadow: 0 20px 40px rgba(15,23,42,.08); }
        label { display: block; margin-top: 1rem; font-weight: 600; }
        input { width: 100%; padding: .75rem; margin-top: .5rem; border: 1px solid #d1d5db; border-radius: 0.75rem; }
        button { margin-top: 1.5rem; width: 100%; padding: .85rem; background: #2563eb; color: white; border: none; border-radius: .75rem; cursor: pointer; }
        button:hover { background: #1d4ed8; }
        .message { margin-top: 1rem; padding: 1rem; border-radius: .75rem; background: #f8fafc; color: #334155; }
        a { color: #2563eb; text-decoration: none; }
    </style>
</head>
<body>
<main>
    <h1>Login</h1>
    <form id="login-form">
        <label>Email<input type="email" name="email" required /></label>
        <label>Password<input type="password" name="password" required minlength="8" /></label>
        <button type="submit">Login</button>
    </form>
    <div id="message" class="message" style="display:none;"></div>
    <p><a href="/">← Back to home</a></p>
</main>
<script>
const formLogin = document.getElementById('login-form');
const messageLogin = document.getElementById('message');
formLogin.addEventListener('submit', async (event) => {
  event.preventDefault();
  const data = {
    email: formLogin.email.value,
    password: formLogin.password.value,
  };
  const res = await fetch('/api/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  const body = await res.json();
  messageLogin.style.display = 'block';
  messageLogin.textContent = body.access_token ? 'Login successful' : body.error || 'Unknown response';
});
</script>
</body>
</html>`))
}

func (s *Server) handleUserPage(c *gin.Context) {
    username := c.Param("username")
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>User Profile | EEP</title>
    <style>
        body { font-family: Inter, system-ui, sans-serif; margin: 0; padding: 2rem; background: #eff6ff; color: #111827; }
        main { max-width: 640px; margin: auto; background: white; border-radius: 18px; padding: 2rem; box-shadow: 0 20px 40px rgba(15,23,42,.08); }
        .heading { display: flex; align-items: center; justify-content: space-between; }
        pre { background: #f8fafc; padding: 1rem; border-radius: 1rem; overflow: auto; }
        a { color: #2563eb; text-decoration: none; }
        button { margin-top: 1rem; padding: .85rem 1.1rem; border-radius: .75rem; border: none; background: #2563eb; color: white; cursor: pointer; }
        button:hover { background: #1d4ed8; }
    </style>
</head>
<body>
<main>
    <div class="heading">
        <div>
            <h1>User profile</h1>
            <p id="subtitle">Loading <strong>%s</strong>...</p>
        </div>
        <a href="/">Home</a>
    </div>
    <button id="load">Reload profile</button>
    <pre id="output">Fetching profile...</pre>
</main>
<script>
const username = '%s';
const load = document.getElementById('load');
const output = document.getElementById('output');
const subtitle = document.getElementById('subtitle');
async function fetchProfile() {
  output.textContent = 'Loading...';
  const res = await fetch('/api/v1/users/' + encodeURIComponent(username));
  const body = await res.json();
  output.textContent = JSON.stringify(body, null, 2);
  subtitle.textContent = res.ok ? 'Profile for ' + username : 'Unable to load profile';
}
load.addEventListener('click', fetchProfile);
fetchProfile();
</script>
</body>
</html>`, username, username)))
}
