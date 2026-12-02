import { For } from 'solid-js'
import { render } from 'solid-js/web'
import './style.css'

const media = (file) => import.meta.env.BASE_URL + 'media/' + file
const repo = 'https://github.com/daief/game-to-steam'
const covers = [
  ['hogwarts', '霍格沃茨之遗'],
  ['flotsam', '浮游世界'],
  ['bloodstained', '赤痕：夜之仪式'],
]

function App() {
  return <>
    <header class="shell">
      <a class="brand" href="#"><img src={media('icon.png')} alt="" />Game2Steam</a>
      <nav aria-label="站点导航"><a href="#video">视频</a><a href={repo}>GitHub ↗</a></nav>
    </header>
    <main class="shell">
      <section class="hero" aria-labelledby="title">
        <div class="intro">
          <p class="platform">Windows · 64 位</p>
          <h1 id="title">让你的喜加一<br /><span>不再吃灰</span></h1>
          <p class="lead">所有 Epic 游戏，通过 Steam 游玩</p>
          <div class="actions">
            <a class="primary" href={repo + '/releases/latest'}>下载 Windows 版 ↗</a>
            <a class="secondary" href="#video">观看视频 ↓</a>
          </div>
        </div>
        <div class="covers" aria-label="游戏封面">
          <For each={covers}>{([id, name]) => <img src={media(id + '-portrait.png')} alt={name} width="600" height="900" />}</For>
        </div>
      </section>
      <section id="video" class="demo" aria-labelledby="video-title">
        <div class="demo-head"><h2 id="video-title">从导入到启动</h2></div>
        <video controls playsinline preload="metadata" aria-label="Game2Steam 产品视频">
          <source src={media('game2steam-overview.mp4')} type="video/mp4" />
          <a href={media('game2steam-overview.mp4')}>下载视频</a>
        </video>
      </section>
    </main>
    <footer class="shell"><span>Game2Steam</span><a href={repo + '/releases'}>版本记录 ↗</a></footer>
  </>
}

render(() => <App />, document.getElementById('app'))
