import { FormEvent, useEffect, useState } from 'react'

type Post = {
  id: number
  title: string
  summary: string
}

type ViewKey = 'register' | 'login' | 'create'

type AuthUser = {
  id: number
  username: string
  email: string
  role: string
  status: string
  bio: string
  avatar_url: string | null
  created_at: string
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://127.0.0.1:8080/api/v1'

const initialRegisterForm = {
  username: '',
  email: '',
  password: '',
}

const initialLoginForm = {
  account: '',
  password: '',
}

const initialPostForm = {
  title: '',
  category: '公告',
  content: '',
}

export function App() {
  const [posts, setPosts] = useState<Post[]>([])
  const [status, setStatus] = useState('loading')
  const [activeView, setActiveView] = useState<ViewKey>('register')
  const [registerForm, setRegisterForm] = useState(initialRegisterForm)
  const [loginForm, setLoginForm] = useState(initialLoginForm)
  const [postForm, setPostForm] = useState(initialPostForm)
  const [authMessage, setAuthMessage] = useState('新用户可以先注册，再切到登录。')
  const [composerMessage, setComposerMessage] = useState('登录后可在此填写标题和正文，后续再接真实接口。')
  const [token, setToken] = useState('')
  const [currentUser, setCurrentUser] = useState<AuthUser | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    const savedToken = window.localStorage.getItem('bbingyan_token') ?? ''
    if (savedToken) {
      setToken(savedToken)
      void loadCurrentUser(savedToken)
    }

    fetch(`${API_BASE_URL}/posts`)
      .then(async (response) => {
        const payload = await response.json()
        setPosts(payload.data?.items ?? [])
        setStatus('ready')
      })
      .catch(() => {
        setStatus('offline')
      })
  }, [])

  async function handleRegisterSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (!registerForm.username || !registerForm.email || !registerForm.password) {
      setAuthMessage('注册信息未填写完整。')
      return
    }

    try {
      setSubmitting(true)

      const response = await fetch(`${API_BASE_URL}/auth/register`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(registerForm),
      })

      const payload = await response.json()
      if (!response.ok) {
        setAuthMessage(payload.message ?? '注册失败。')
        return
      }

      setAuthMessage(`注册成功：${payload.data.username}，请继续登录。`)
      setRegisterForm(initialRegisterForm)
      setActiveView('login')
    } catch {
      setAuthMessage('注册请求失败，请确认后端服务已启动。')
    } finally {
      setSubmitting(false)
    }
  }

  async function handleLoginSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (!loginForm.account || !loginForm.password) {
      setAuthMessage('请输入账号和密码。')
      return
    }

    try {
      setSubmitting(true)

      const response = await fetch(`${API_BASE_URL}/auth/login`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(loginForm),
      })

      const payload = await response.json()
      if (!response.ok) {
        setAuthMessage(payload.message ?? '登录失败。')
        return
      }

      const nextToken = payload.data.access_token as string
      const nextUser = payload.data.user as AuthUser

      window.localStorage.setItem('bbingyan_token', nextToken)
      setToken(nextToken)
      setCurrentUser(nextUser)
      setAuthMessage(`登录成功：${nextUser.username}`)
      setLoginForm(initialLoginForm)
      setActiveView('create')
      setComposerMessage(`欢迎回来，${nextUser.username}。现在可以直接发帖。`)
    } catch {
      setAuthMessage('登录请求失败，请确认后端服务已启动。')
    } finally {
      setSubmitting(false)
    }
  }

  async function handlePostSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (!postForm.title || !postForm.content) {
      setComposerMessage('标题和正文不能为空。')
      return
    }

    if (!token) {
      setComposerMessage('请先登录，再发布帖子。')
      setActiveView('login')
      return
    }

    try {
      setSubmitting(true)

      const response = await fetch(`${API_BASE_URL}/posts`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(postForm),
      })

      const payload = await response.json()
      if (!response.ok) {
        setComposerMessage(payload.message ?? '发帖失败。')
        return
      }

      const createdPost = payload.data as Post
      setPosts((currentPosts) => [createdPost, ...currentPosts])
      setComposerMessage(`发帖成功：${createdPost.title}`)
      setPostForm(initialPostForm)
    } catch {
      setComposerMessage('发帖请求失败，请确认后端服务已启动。')
    } finally {
      setSubmitting(false)
    }
  }

  async function loadCurrentUser(accessToken: string) {
    try {
      const response = await fetch(`${API_BASE_URL}/me`, {
        headers: {
          Authorization: `Bearer ${accessToken}`,
        },
      })

      const payload = await response.json()
      if (!response.ok) {
        window.localStorage.removeItem('bbingyan_token')
        setToken('')
        setCurrentUser(null)
        return
      }

      setCurrentUser(payload.data as AuthUser)
      setAuthMessage(`已恢复登录状态：${payload.data.username}`)
      setComposerMessage(`欢迎回来，${payload.data.username}。现在可以直接发帖。`)
    } catch {
      setAuthMessage('未能恢复登录状态。')
    }
  }

  return (
    <main className="shell">
      <section className="hero-panel">
        <div className="hero-copy">
          <span className="eyebrow">BBingYan Forum</span>
          <h1>先把用户入口做出来：注册、登录、发帖。</h1>
          <p>
            当前界面先完成前端交互流程，保留对本地 Go 服务帖子列表的读取。后续接入真实接口时，可以直接把提交逻辑替换为 API 调用。
          </p>

          <div className="status-strip">
            <div className="status-chip">
              <span className="status-dot" data-online={status === 'ready'} />
              后端
            </div>
            <strong>{status === 'ready' ? '已连接' : status === 'offline' ? '未连接' : '加载中'}</strong>
          </div>

          <div className="hero-notes">
            <div className="note-card">
              <h3>当前目标</h3>
              <p>为首版论坛补齐面向普通用户的核心入口，便于继续接后端认证与发帖接口。</p>
            </div>
            <div className="note-card accent">
              <h3>下一步接口</h3>
              <p>{currentUser ? `当前登录：${currentUser.username}` : 'POST /auth/register、POST /auth/login、POST /posts'}</p>
            </div>
          </div>
        </div>

        <div className="hero-rail">
          <nav className="tabbar" aria-label="用户操作切换">
            <button
              className={activeView === 'register' ? 'tab active' : 'tab'}
              onClick={() => setActiveView('register')}
              type="button"
            >
              注册
            </button>
            <button
              className={activeView === 'login' ? 'tab active' : 'tab'}
              onClick={() => setActiveView('login')}
              type="button"
            >
              登录
            </button>
            <button
              className={activeView === 'create' ? 'tab active' : 'tab'}
              onClick={() => setActiveView('create')}
              type="button"
            >
              发帖
            </button>
          </nav>

          <section className="workspace-card">
            {activeView === 'register' ? (
              <form className="form-grid" onSubmit={handleRegisterSubmit}>
                <div className="section-heading">
                  <h2>创建账号</h2>
                  <p>先完成用户注册表单，后面直接接注册接口。</p>
                </div>

                <label>
                  用户名
                  <input
                    onChange={(event) =>
                      setRegisterForm((current) => ({ ...current, username: event.target.value }))
                    }
                    placeholder="例如：alice"
                    value={registerForm.username}
                  />
                </label>

                <label>
                  邮箱
                  <input
                    onChange={(event) =>
                      setRegisterForm((current) => ({ ...current, email: event.target.value }))
                    }
                    placeholder="alice@example.com"
                    type="email"
                    value={registerForm.email}
                  />
                </label>

                <label>
                  密码
                  <input
                    onChange={(event) =>
                      setRegisterForm((current) => ({ ...current, password: event.target.value }))
                    }
                    placeholder="至少 8 位"
                    type="password"
                    value={registerForm.password}
                  />
                </label>

                <button className="primary-button" type="submit">
                  {submitting ? '提交中...' : '注册账号'}
                </button>
              </form>
            ) : null}

            {activeView === 'login' ? (
              <form className="form-grid" onSubmit={handleLoginSubmit}>
                <div className="section-heading">
                  <h2>登录论坛</h2>
                  <p>支持用户名或邮箱作为账号字段，后续对接 JWT 登录。</p>
                </div>

                <label>
                  账号
                  <input
                    onChange={(event) =>
                      setLoginForm((current) => ({ ...current, account: event.target.value }))
                    }
                    placeholder="用户名或邮箱"
                    value={loginForm.account}
                  />
                </label>

                <label>
                  密码
                  <input
                    onChange={(event) =>
                      setLoginForm((current) => ({ ...current, password: event.target.value }))
                    }
                    placeholder="请输入密码"
                    type="password"
                    value={loginForm.password}
                  />
                </label>

                <button className="primary-button" type="submit">
                  {submitting ? '提交中...' : '登录'}
                </button>
              </form>
            ) : null}

            {activeView === 'create' ? (
              <form className="form-grid" onSubmit={handlePostSubmit}>
                <div className="section-heading">
                  <h2>发布帖子</h2>
                  <p>先实现标题、分类、正文三项核心输入，后续再接附件和标签。</p>
                </div>

                <label>
                  标题
                  <input
                    onChange={(event) =>
                      setPostForm((current) => ({ ...current, title: event.target.value }))
                    }
                    placeholder="输入一个明确的帖子标题"
                    value={postForm.title}
                  />
                </label>

                <label>
                  分类
                  <select
                    onChange={(event) =>
                      setPostForm((current) => ({ ...current, category: event.target.value }))
                    }
                    value={postForm.category}
                  >
                    <option value="公告">公告</option>
                    <option value="问答">问答</option>
                    <option value="分享">分享</option>
                  </select>
                </label>

                <label>
                  正文
                  <textarea
                    onChange={(event) =>
                      setPostForm((current) => ({ ...current, content: event.target.value }))
                    }
                    placeholder="描述你的问题、经验或观点"
                    rows={7}
                    value={postForm.content}
                  />
                </label>

                <button className="primary-button" type="submit">
                  {submitting ? '提交中...' : '提交帖子'}
                </button>
              </form>
            ) : null}

            <div className="feedback-box">
              <strong>状态提示</strong>
              <p>{activeView === 'create' ? composerMessage : authMessage}</p>
            </div>
          </section>
        </div>
      </section>

      <section className="content-grid">
        <article className="info-panel">
          <div className="section-heading compact">
            <h2>接入建议</h2>
            <p>前端事件已拆清，后面直接替换提交逻辑即可。</p>
          </div>
          <ul className="bullet-list">
            <li>注册表单对接 `POST /auth/register`</li>
            <li>登录后保存 access token，并切到发帖视图</li>
            <li>发帖表单对接 `POST /posts`，失败时回显错误</li>
          </ul>
        </article>

        <section className="post-feed">
          <div className="section-heading compact">
            <h2>帖子预览</h2>
            <p>保留现有后端读取；若后端未启动，仍可预览本地新增帖子。</p>
          </div>

          {posts.length === 0 ? (
            <div className="empty-state">暂无帖子数据，请确认后端已启动或先在发帖面板中提交演示内容。</div>
          ) : (
            posts.map((post) => (
              <article className="post-card" key={post.id}>
                <div className="post-card-top">
                  <span className="mini-tag">{post.id.toString().slice(-4)}</span>
                  <span className="mini-tag soft">可见预览</span>
                </div>
                <h3>{post.title}</h3>
                <p>{post.summary}</p>
              </article>
            ))
          )}
        </section>
      </section>
    </main>
  )
}
