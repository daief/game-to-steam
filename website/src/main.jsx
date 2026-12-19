import { For } from "solid-js";
import { render } from "solid-js/web";
import settingsImage from "../../docs/images/settings.png";
import "./style.css";

const media = (file) => import.meta.env.BASE_URL + "media/" + file;
const repo = "https://github.com/daief/game-to-steam";
const covers = [
  ["hogwarts", "霍格沃茨之遗"],
  ["flotsam", "浮游世界"],
  ["bloodstained", "赤痕：夜之仪式"],
];

function tiltStage(event) {
  if (
    event.pointerType !== "mouse" ||
    matchMedia("(prefers-reduced-motion: reduce)").matches
  )
    return;
  const stage = event.currentTarget;
  const bounds = stage.getBoundingClientRect();
  stage.style.setProperty(
    "--yaw",
    `${((event.clientX - bounds.left) / bounds.width - 0.5) * 8}deg`,
  );
  stage.style.setProperty(
    "--pitch",
    `${(0.5 - (event.clientY - bounds.top) / bounds.height) * 7}deg`,
  );
}

function App() {
  let overviewVideo;

  return (
    <>
      <header class="shell">
        <a class="brand" href="#">
          <img src={media("icon.png")} alt="" />
          GameToSteam
        </a>
        <nav aria-label="站点导航">
          <a href="#video">视频</a>
          <a href="#guide">使用说明</a>
          <a class="icon-link" href={repo}>
            <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path d="M12 .75a11.25 11.25 0 0 0-3.56 21.92c.56.1.77-.24.77-.54v-2.1c-3.13.68-3.79-1.33-3.79-1.33-.51-1.3-1.25-1.65-1.25-1.65-1.02-.7.08-.68.08-.68 1.13.08 1.73 1.16 1.73 1.16 1 1.72 2.63 1.22 3.27.93.1-.73.39-1.22.71-1.5-2.5-.28-5.12-1.25-5.12-5.57 0-1.23.44-2.23 1.16-3.02-.12-.28-.5-1.43.11-2.98 0 0 .95-.3 3.1 1.15a10.8 10.8 0 0 1 5.6 0c2.15-1.45 3.1-1.15 3.1-1.15.61 1.55.23 2.7.11 2.98.72.79 1.16 1.79 1.16 3.02 0 4.33-2.63 5.28-5.14 5.56.4.35.77 1.03.77 2.08v3.1c0 .3.2.65.78.54A11.25 11.25 0 0 0 12 .75Z" />
            </svg>
            GitHub
          </a>
        </nav>
      </header>
      <main class="shell">
        <section class="hero" aria-labelledby="title">
          <div class="intro">
            <h1 id="title">
              让你的喜加一
              <br />
              <span>不再吃灰</span>
            </h1>
            <p class="lead">所有 Epic 游戏，通过 Steam 游玩</p>
            <div class="actions">
              <a class="primary icon-link" href={repo + "/releases/latest"}>
                <svg
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.8"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <path d="M3 5.5 21 3v18L3 18.5zM3 12h18M11 4.4v15.2" />
                </svg>
                下载 Windows 版
              </a>
              <a
                class="secondary icon-link"
                href="#video"
                onClick={() => {
                  overviewVideo.play().catch(() => {
                    // The native controls remain available if the browser blocks playback.
                  });
                }}
              >
                <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                  <path d="M8 4.7v14.6L20 12z" />
                </svg>
                观看视频
              </a>
            </div>
            <p class="platform">Windows 64 位</p>
            <p class="platform">
              本站展示的所有游戏仅用于测试和演示，使用 GameToSteam
              不代表您拥有这些游戏或已获得游玩授权。
            </p>
          </div>
          <div
            class="stage"
            onPointerMove={tiltStage}
            onPointerLeave={(event) => {
              event.currentTarget.style.removeProperty("--yaw");
              event.currentTarget.style.removeProperty("--pitch");
            }}
          >
            <div class="stage-scene">
              <div class="library">
                <img
                  src={media("steam-library.png")}
                  width="2102"
                  height="1113"
                  alt="Steam 游戏库中的浮游世界和开始游戏按钮"
                />
              </div>
              <div class="covers">
                <For each={covers}>
                  {([id, name]) => (
                    <img
                      src={media(id + "-portrait.png")}
                      alt={name}
                      width="600"
                      height="900"
                    />
                  )}
                </For>
              </div>
            </div>
          </div>
        </section>
        <section id="video" class="demo" aria-labelledby="video-title">
          <div class="demo-head">
            <h2 id="video-title">在 Steam，按下开始</h2>
          </div>
          <video
            ref={overviewVideo}
            controls
            playsinline
            preload="none"
            poster={media("gametosteam-overview-poster.jpg")}
            aria-label="GameToSteam 产品视频"
          >
            <source src={media("gametosteam-overview.mp4")} type="video/mp4" />
            <a href={media("gametosteam-overview.mp4")}>下载视频</a>
          </video>
        </section>
        <section id="guide" class="guide" aria-labelledby="guide-title">
          <div class="demo-head">
            <h2 id="guide-title">使用说明</h2>
          </div>
          <ol class="guide-steps">
            <li>
              <h3>下载并打开</h3>
              <p>
                <a href={repo + "/releases/latest"}>下载 Windows 版</a>
                ，安装后打开
                GameToSteam。使用便携版时，解压到同一目录即可运行。游戏先在 Epic
                客户端安装。
              </p>
            </li>
            <li>
              <div>
                <h3>
                  登录 Epic <span>必需</span>
                </h3>
                <p>
                  在「设置」打开 Epic
                  登录页，登录后把授权码粘贴回应用。认证信息仅保存在本机，不会上报。
                </p>
                <p>找不到游戏？在「设置」里扫描或选择路径，再保存。</p>
              </div>
              <a href={settingsImage} aria-label="查看设置页面原图">
                <img
                  src={settingsImage}
                  loading="lazy"
                  alt="设置页面，顶部是 Steam 和 Epic 路径，中部是 Epic 认证和 SteamGridDB API Key"
                />
              </a>
            </li>
            <li>
              <div>
                <h3>导入游戏</h3>
                <p>
                  退出 Steam，在「Epic
                  游戏」里勾选《浮游世界》，点击「导入所选」。
                </p>
              </div>
              <a
                href={media("flotsam-import.jpg")}
                aria-label="查看导入页面原图"
              >
                <img
                  src={media("flotsam-import.jpg")}
                  width="1120"
                  height="600"
                  loading="lazy"
                  alt="Epic 游戏列表中勾选了《浮游世界》，右下角显示导入所选（1）"
                />
              </a>
            </li>
            <li>
              <div>
                <h3>
                  设置封面 <span>选填</span>
                </h3>
                <p>
                  退出 Steam，在「Steam
                  快捷方式」选中《浮游世界》，进入「封面配置」，选图后保存。
                </p>
                <p>
                  在线搜图和自动补图需在「设置」填入{" "}
                  <a href="https://www.steamgriddb.com/profile/preferences/api">
                    SteamGridDB API Key
                  </a>
                  。本地选图可直接使用。
                </p>
              </div>
              <a
                href={media("flotsam-artwork.jpg")}
                aria-label="查看封面配置原图"
              >
                <img
                  src={media("flotsam-artwork.jpg")}
                  width="1120"
                  height="600"
                  loading="lazy"
                  alt="《浮游世界》的封面配置页面，显示竖版封面候选和保存按钮"
                />
              </a>
            </li>
            <li>
              <div>
                <h3>从 Steam 直接启动游戏</h3>
                <p>
                  重新打开
                  Steam，在游戏库中找到《浮游世界》，点击「开始游戏」即可游玩，无需打开
                  Epic 启动器。
                </p>
                <p>
                  支持 Steam 控制器，也可以通过 Steam Input 自定义手柄按键映射。
                </p>
              </div>
              <a
                href={media("steam-library.png")}
                aria-label="查看 Steam 游戏库原图"
              >
                <img
                  src={media("steam-library.png")}
                  width="2102"
                  height="1113"
                  loading="lazy"
                  alt="Steam 游戏库中的《浮游世界》和绿色的「开始游戏」按钮"
                />
              </a>
            </li>
          </ol>
        </section>
      </main>
      <footer class="shell">
        <span>GameToSteam</span>
        <a href={repo + "/releases"}>版本记录</a>
      </footer>
    </>
  );
}

render(() => <App />, document.getElementById("app"));
