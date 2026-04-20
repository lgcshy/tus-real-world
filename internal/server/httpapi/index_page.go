package httpapi

const indexHTML = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Simple File Share</title>
  <style>
    :root {
      --bg: #060708;
      --bg-soft: #0d0f12;
      --card: rgba(16, 18, 22, 0.86);
      --card-border: rgba(255, 255, 255, 0.14);
      --text: #f5f7fb;
      --muted: #98a0ab;
      --line: rgba(255, 255, 255, 0.12);
      --ok: #67f7b1;
      --warn: #ffc857;
      --bad: #ff6b6b;
      --accent: #ffffff;
      --shadow: 0 24px 48px rgba(0, 0, 0, 0.35);
      --radius-lg: 20px;
      --radius-md: 12px;
      --radius-sm: 10px;
    }

    * { box-sizing: border-box; }

    html, body {
      margin: 0;
      background: radial-gradient(130% 120% at 20% 0%, #101219 0%, #060708 55%, #040506 100%);
      color: var(--text);
      font-family: "Sora", "Space Grotesk", "IBM Plex Sans", "PingFang SC", sans-serif;
      min-height: 100%;
    }

    body::before {
      content: "";
      position: fixed;
      inset: 0;
      background-image:
        linear-gradient(rgba(255, 255, 255, 0.03) 1px, transparent 1px),
        linear-gradient(90deg, rgba(255, 255, 255, 0.03) 1px, transparent 1px);
      background-size: 40px 40px;
      mask-image: radial-gradient(circle at 50% 30%, black, transparent 80%);
      pointer-events: none;
      z-index: 0;
    }

    body::after {
      content: "";
      position: fixed;
      inset: 0;
      background:
        radial-gradient(circle at 12% 16%, rgba(255, 255, 255, 0.12), transparent 42%),
        radial-gradient(circle at 84% 24%, rgba(255, 255, 255, 0.07), transparent 38%),
        radial-gradient(circle at 58% 86%, rgba(255, 255, 255, 0.07), transparent 42%);
      filter: blur(10px);
      pointer-events: none;
      z-index: 0;
    }

    .shell {
      position: relative;
      z-index: 1;
      max-width: 1160px;
      margin: 0 auto;
      padding: 36px 20px 56px;
      animation: fadein 0.5s ease;
    }

    .hero {
      margin-bottom: 18px;
      border: 1px solid var(--line);
      border-radius: var(--radius-lg);
      background: linear-gradient(140deg, rgba(255, 255, 255, 0.08), rgba(255, 255, 255, 0.02));
      box-shadow: var(--shadow);
      padding: 16px;
      backdrop-filter: blur(8px);
    }

    .hero-top {
      display: flex;
      align-items: baseline;
      justify-content: space-between;
      gap: 16px;
      flex-wrap: wrap;
    }

    .tag {
      display: inline-flex;
      align-items: center;
      padding: 4px 8px;
      border: 1px solid var(--line);
      border-radius: 999px;
      color: var(--muted);
      font-size: 10px;
      letter-spacing: 0.12em;
      text-transform: uppercase;
    }

    h1 {
      margin: 6px 0 6px;
      font-size: clamp(24px, 3.2vw, 36px);
      letter-spacing: 0.04em;
      text-transform: uppercase;
      line-height: 1.06;
    }

    .hero p {
      margin: 0;
      color: var(--muted);
      font-size: 12px;
      line-height: 1.45;
      max-width: 620px;
    }

    .grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 18px;
    }

    .panel {
      border: 1px solid var(--card-border);
      border-radius: var(--radius-lg);
      background: var(--card);
      box-shadow: var(--shadow);
      padding: 18px;
      backdrop-filter: blur(10px);
    }

    .panel h2 {
      margin: 0;
      font-size: 20px;
      letter-spacing: 0.03em;
      text-transform: uppercase;
    }

    .panel-sub {
      margin: 8px 0 16px;
      color: var(--muted);
      font-size: 13px;
      line-height: 1.55;
    }

    .input,
    .btn,
    .mono-input {
      width: 100%;
      border: 1px solid var(--line);
      border-radius: var(--radius-sm);
      background: rgba(10, 11, 14, 0.75);
      color: var(--text);
      font-size: 14px;
      padding: 12px 13px;
      transition: border-color 0.2s ease, transform 0.2s ease, box-shadow 0.2s ease;
    }

    .input:focus,
    .mono-input:focus {
      outline: none;
      border-color: rgba(255, 255, 255, 0.56);
      box-shadow: 0 0 0 3px rgba(255, 255, 255, 0.1);
    }

    .btn {
      width: auto;
      cursor: pointer;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      font-weight: 600;
      background: linear-gradient(180deg, rgba(255, 255, 255, 0.18), rgba(255, 255, 255, 0.08));
    }

    .btn:hover:not(:disabled) {
      transform: translateY(-1px);
      border-color: rgba(255, 255, 255, 0.45);
    }

    .btn:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }

    .btn-primary {
      background: linear-gradient(180deg, rgba(255, 255, 255, 0.26), rgba(255, 255, 255, 0.11));
    }

    .btn-ghost {
      background: rgba(255, 255, 255, 0.05);
    }

    .row {
      display: flex;
      gap: 10px;
      flex-wrap: wrap;
      margin-bottom: 12px;
    }

    .row > * { flex: 1; min-width: 0; }

    .drop-zone {
      margin: 12px 0;
      border: 1.5px dashed rgba(255, 255, 255, 0.35);
      border-radius: var(--radius-md);
      min-height: 170px;
      display: grid;
      place-content: center;
      text-align: center;
      gap: 8px;
      color: var(--muted);
      padding: 20px;
      background: linear-gradient(170deg, rgba(255, 255, 255, 0.05), rgba(255, 255, 255, 0.015));
      transition: border-color 0.2s ease, background 0.2s ease, transform 0.2s ease;
      cursor: pointer;
      user-select: none;
    }

    .drop-zone .big {
      color: var(--text);
      font-size: 16px;
      letter-spacing: 0.05em;
      text-transform: uppercase;
    }

    .drop-zone.is-dragover {
      border-color: rgba(255, 255, 255, 0.8);
      background: linear-gradient(170deg, rgba(255, 255, 255, 0.14), rgba(255, 255, 255, 0.04));
      transform: translateY(-1px);
    }

    .file-meta {
      min-height: 42px;
      border: 1px solid var(--line);
      border-radius: var(--radius-sm);
      padding: 10px 12px;
      background: rgba(255, 255, 255, 0.02);
      font-size: 13px;
      color: var(--muted);
      line-height: 1.5;
    }

    .status {
      margin-top: 10px;
      border: 1px solid var(--line);
      border-radius: var(--radius-sm);
      padding: 10px 12px;
      font-size: 13px;
      line-height: 1.5;
      color: var(--muted);
      background: rgba(255, 255, 255, 0.02);
      min-height: 42px;
    }

    .status.ok {
      color: var(--ok);
      border-color: rgba(103, 247, 177, 0.45);
      background: rgba(103, 247, 177, 0.1);
    }

    .status.warn {
      color: var(--warn);
      border-color: rgba(255, 200, 87, 0.45);
      background: rgba(255, 200, 87, 0.1);
    }

    .status.error {
      color: var(--bad);
      border-color: rgba(255, 107, 107, 0.45);
      background: rgba(255, 107, 107, 0.1);
    }

    .progress-box { margin-top: 12px; }

    .progress-track {
      position: relative;
      width: 100%;
      height: 12px;
      border-radius: 999px;
      overflow: hidden;
      border: 1px solid var(--line);
      background: rgba(255, 255, 255, 0.05);
    }

    .progress-fill {
      height: 100%;
      width: 0;
      background: linear-gradient(90deg, #ffffff, #b8bec8);
      box-shadow: 0 0 18px rgba(255, 255, 255, 0.35);
      transition: width 0.18s ease;
    }

    .progress-track.indeterminate .progress-fill {
      width: 35%;
      animation: indeterminate 1.2s linear infinite;
    }

    .progress-text {
      margin-top: 8px;
      color: var(--muted);
      font-size: 12px;
      min-height: 16px;
    }

    .result {
      margin-top: 14px;
      border: 1px solid var(--line);
      border-radius: var(--radius-md);
      padding: 12px;
      background: rgba(255, 255, 255, 0.03);
    }

    .result h3 {
      margin: 0 0 10px;
      font-size: 13px;
      letter-spacing: 0.08em;
      text-transform: uppercase;
      color: var(--muted);
    }

    .kv {
      display: flex;
      flex-direction: column;
      gap: 8px;
    }

    .kv-line {
      display: flex;
      gap: 8px;
      align-items: center;
      flex-wrap: wrap;
    }

    .k {
      min-width: 74px;
      font-size: 12px;
      text-transform: uppercase;
      letter-spacing: 0.06em;
      color: var(--muted);
    }

    .v {
      flex: 1;
      min-width: 0;
      font-size: 13px;
      color: var(--text);
      word-break: break-all;
    }

    .mono-input {
      font-family: "JetBrains Mono", "Cascadia Code", monospace;
      font-size: 12px;
      background: rgba(0, 0, 0, 0.55);
    }

    .button-line {
      margin-top: 10px;
      display: flex;
      gap: 8px;
      flex-wrap: wrap;
    }

    .hint {
      margin-top: 8px;
      font-size: 12px;
      color: var(--muted);
    }

    .download-meta {
      margin-top: 10px;
      border: 1px solid var(--line);
      border-radius: var(--radius-sm);
      padding: 10px 12px;
      background: rgba(255, 255, 255, 0.02);
      font-size: 13px;
      color: var(--muted);
      line-height: 1.55;
      min-height: 72px;
    }

    .download-meta strong { color: var(--text); }

    @keyframes indeterminate {
      0% { transform: translateX(-130%); }
      100% { transform: translateX(340%); }
    }

    @keyframes fadein {
      from { opacity: 0; transform: translateY(8px); }
      to { opacity: 1; transform: translateY(0); }
    }

    @media (max-width: 980px) {
      .grid { grid-template-columns: 1fr; }
      .hero { padding: 14px; }
      .panel { padding: 15px; }
      h1 { font-size: clamp(20px, 7vw, 30px); }
    }
  </style>
  <script src="https://cdn.jsdelivr.net/npm/tus-js-client@4/dist/tus.min.js"></script>
</head>
<body>
  <main class="shell">
    <section class="hero">
      <div class="hero-top">
        <span class="tag">Temporary Transfer Node</span>
      </div>
      <h1>Simple File Share</h1>
      <p>临时文件传输，支持大文件断点续传、拖拽上传与实时进度。上传后生成分享码，有效期内可重复下载。</p>
    </section>

    <section class="grid">
      <article class="panel">
        <h2>上传文件</h2>
        <p class="panel-sub">默认公开上传。可切换为私密分享并设置下载口令；留空则自动生成。当前服务仅支持单文件上传。</p>

        <div class="row">
          <select class="input" id="uploadVisibility">
            <option value="public">公开分享</option>
            <option value="private">私密分享（需下载口令）</option>
          </select>
        </div>

        <div class="row">
          <input class="input" id="downloadPasswordInput" type="text" placeholder="下载口令（私密模式可留空自动生成）" autocomplete="off" />
        </div>

        <div id="dropZone" class="drop-zone" tabindex="0" role="button" aria-label="拖拽上传区域">
          <div class="big">拖拽文件到此处</div>
          <div>或点击选择文件</div>
          <div class="hint">单文件 · 支持断点续传（Tus）</div>
        </div>
        <input id="fileInput" type="file" hidden />

        <div class="file-meta" id="fileMeta">尚未选择文件</div>

        <div class="row" style="margin-top:12px; margin-bottom:0;">
          <button class="btn btn-primary" id="uploadBtn">开始上传</button>
        </div>

        <div class="progress-box">
          <div class="progress-track" id="uploadProgressTrack">
            <div class="progress-fill" id="uploadProgressFill"></div>
          </div>
          <div class="progress-text" id="uploadProgressText">等待上传</div>
        </div>

        <div class="status" id="uploadStatus">就绪</div>

        <div class="result" id="uploadResult" hidden>
          <h3>分享信息</h3>
          <div class="kv">
            <div class="kv-line"><span class="k">分享码</span><span class="v" id="shareCodeValue">-</span></div>
            <div class="kv-line"><span class="k">到期时间</span><span class="v" id="expiresAtValue">-</span></div>
            <div class="kv-line"><span class="k">下载口令</span><span class="v" id="downloadPasswordValue">-</span></div>
            <div class="kv-line">
              <span class="k">下载链接</span>
              <input class="mono-input" id="shareLinkValue" readonly />
            </div>
          </div>
          <div class="button-line">
            <button class="btn btn-ghost" id="copyCodeBtn" type="button">复制分享码</button>
            <button class="btn btn-ghost" id="copyLinkBtn" type="button">复制下载链接</button>
            <button class="btn btn-ghost" id="copyPasswordBtn" type="button">复制下载口令</button>
          </div>
        </div>
      </article>

      <article class="panel">
        <h2>下载文件</h2>
        <p class="panel-sub">输入分享码查询文件信息后开始下载。下载过程自动选择流式写盘或内存回退，并显示实时进度。</p>

        <div class="row">
          <input class="input" id="shareCodeInput" placeholder="输入分享码" autocomplete="off" />
        </div>
        <div class="row">
          <input class="input" id="downloadPasswordQueryInput" placeholder="私密分享下载口令（公开文件可留空）" autocomplete="off" />
        </div>

        <div class="row" style="margin-bottom:0;">
          <button class="btn" id="queryBtn">查询文件</button>
          <button class="btn btn-primary" id="downloadBtn" disabled>开始下载</button>
        </div>

        <div class="download-meta" id="downloadFileMeta">尚未查询文件</div>

        <div class="progress-box">
          <div class="progress-track" id="downloadProgressTrack">
            <div class="progress-fill" id="downloadProgressFill"></div>
          </div>
          <div class="progress-text" id="downloadProgressText">等待下载</div>
        </div>

        <div class="status" id="downloadStatus">就绪</div>
      </article>
    </section>
  </main>

<script>
(function () {
  var BASE = '{{BASE_PATH}}';
  var selectedFile = null;
  var currentShare = null;

  var uploadVisibility = document.getElementById('uploadVisibility');
  var downloadPasswordInput = document.getElementById('downloadPasswordInput');
  var dropZone = document.getElementById('dropZone');
  var fileInput = document.getElementById('fileInput');
  var fileMeta = document.getElementById('fileMeta');
  var uploadBtn = document.getElementById('uploadBtn');
  var uploadStatus = document.getElementById('uploadStatus');
  var uploadProgressTrack = document.getElementById('uploadProgressTrack');
  var uploadProgressFill = document.getElementById('uploadProgressFill');
  var uploadProgressText = document.getElementById('uploadProgressText');
  var uploadResult = document.getElementById('uploadResult');
  var shareCodeValue = document.getElementById('shareCodeValue');
  var expiresAtValue = document.getElementById('expiresAtValue');
  var downloadPasswordValue = document.getElementById('downloadPasswordValue');
  var shareLinkValue = document.getElementById('shareLinkValue');
  var copyCodeBtn = document.getElementById('copyCodeBtn');
  var copyLinkBtn = document.getElementById('copyLinkBtn');
  var copyPasswordBtn = document.getElementById('copyPasswordBtn');

  var shareCodeInput = document.getElementById('shareCodeInput');
  var downloadPasswordQueryInput = document.getElementById('downloadPasswordQueryInput');
  var queryBtn = document.getElementById('queryBtn');
  var downloadBtn = document.getElementById('downloadBtn');
  var downloadFileMeta = document.getElementById('downloadFileMeta');
  var downloadStatus = document.getElementById('downloadStatus');
  var downloadProgressTrack = document.getElementById('downloadProgressTrack');
  var downloadProgressFill = document.getElementById('downloadProgressFill');
  var downloadProgressText = document.getElementById('downloadProgressText');

  bindUploadEvents();
  bindDownloadEvents();

  function bindUploadEvents() {
    dropZone.addEventListener('click', function () {
      fileInput.click();
    });

    dropZone.addEventListener('keydown', function (event) {
      if (event.key === 'Enter' || event.key === ' ') {
        event.preventDefault();
        fileInput.click();
      }
    });

    fileInput.addEventListener('change', function () {
      if (!fileInput.files || fileInput.files.length === 0) {
        return;
      }
      chooseFile(fileInput.files);
    });

    ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(function (type) {
      dropZone.addEventListener(type, function (event) {
        event.preventDefault();
        event.stopPropagation();
      });
    });

    ['dragenter', 'dragover'].forEach(function (type) {
      dropZone.addEventListener(type, function () {
        dropZone.classList.add('is-dragover');
      });
    });

    ['dragleave', 'drop'].forEach(function (type) {
      dropZone.addEventListener(type, function () {
        dropZone.classList.remove('is-dragover');
      });
    });

    dropZone.addEventListener('drop', function (event) {
      if (!event.dataTransfer || !event.dataTransfer.files || event.dataTransfer.files.length === 0) {
        return;
      }
      chooseFile(event.dataTransfer.files);
    });

    uploadBtn.addEventListener('click', startUpload);

    copyCodeBtn.addEventListener('click', function () {
      if (!shareCodeValue.textContent || shareCodeValue.textContent === '-') {
        return;
      }
      copyText(shareCodeValue.textContent).then(function () {
        setStatus(uploadStatus, '分享码已复制', 'ok');
      }).catch(function (err) {
        setStatus(uploadStatus, '复制失败: ' + err.message, 'error');
      });
    });

    copyLinkBtn.addEventListener('click', function () {
      if (!shareLinkValue.value) {
        return;
      }
      copyText(shareLinkValue.value).then(function () {
        setStatus(uploadStatus, '下载链接已复制', 'ok');
      }).catch(function (err) {
        setStatus(uploadStatus, '复制失败: ' + err.message, 'error');
      });
    });

    copyPasswordBtn.addEventListener('click', function () {
      if (!downloadPasswordValue.textContent || downloadPasswordValue.textContent === '-') {
        return;
      }
      copyText(downloadPasswordValue.textContent).then(function () {
        setStatus(uploadStatus, '下载口令已复制', 'ok');
      }).catch(function (err) {
        setStatus(uploadStatus, '复制失败: ' + err.message, 'error');
      });
    });

    uploadVisibility.addEventListener('change', syncUploadPrivacyUI);
    syncUploadPrivacyUI();

    downloadPasswordInput.addEventListener('keydown', function (event) {
      if (event.key === 'Enter') {
        startUpload();
      }
    });
  }

  function bindDownloadEvents() {
    queryBtn.addEventListener('click', queryShare);
    downloadBtn.addEventListener('click', startDownload);

    shareCodeInput.addEventListener('keydown', function (event) {
      if (event.key === 'Enter') {
        queryShare();
      }
    });

    downloadPasswordQueryInput.addEventListener('keydown', function (event) {
      if (event.key === 'Enter') {
        startDownload();
      }
    });
  }

  function syncUploadPrivacyUI() {
    var isPrivate = uploadVisibility.value === 'private';
    downloadPasswordInput.disabled = !isPrivate;
    if (!isPrivate) {
      downloadPasswordInput.value = '';
    }
  }

  function chooseFile(fileList) {
    if (!fileList || fileList.length === 0) {
      return;
    }
    if (fileList.length > 1) {
      setStatus(uploadStatus, '仅支持单文件上传，已自动选择第一个文件。', 'warn');
    }

    selectedFile = fileList[0];
    fileMeta.innerHTML =
      '<strong>文件名:</strong> ' + escapeHTML(selectedFile.name) +
      '<br><strong>大小:</strong> ' + formatBytes(selectedFile.size) +
      '<br><strong>类型:</strong> ' + (selectedFile.type || 'application/octet-stream');

    resetProgress(uploadProgressTrack, uploadProgressFill, uploadProgressText, '等待上传');
    uploadResult.hidden = true;
  }

  async function startUpload() {
    if (!selectedFile) {
      setStatus(uploadStatus, '请先选择文件。', 'error');
      return;
    }
    if (!window.tus || !window.tus.Upload) {
      setStatus(uploadStatus, 'Tus 上传组件加载失败，请刷新页面后重试。', 'error');
      return;
    }

    uploadBtn.disabled = true;
    setStatus(uploadStatus, '初始化上传中...', 'warn');
    setProgress(uploadProgressTrack, uploadProgressFill, uploadProgressText, 0, selectedFile.size);

    try {
      var initRes = await fetch(BASE + '/api/upload/init', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({})
      });
      var initData = await readJSON(initRes);
      if (!initRes.ok) {
        throw new Error((initData && initData.error) || '初始化失败');
      }

      var completionToken = initData.uploadToken;
      var tusUpload = new window.tus.Upload(selectedFile, {
        endpoint: initData.tusEndpoint,
        retryDelays: [0, 1000, 3000, 5000, 8000],
        metadata: {
          filename: selectedFile.name,
          filetype: selectedFile.type || 'application/octet-stream',
          token: initData.uploadToken
        },
        onError: function (err) {
          setStatus(uploadStatus, '上传失败: ' + err.message, 'error');
          uploadBtn.disabled = false;
        },
        onProgress: function (uploaded, total) {
          setProgress(uploadProgressTrack, uploadProgressFill, uploadProgressText, uploaded, total);
        },
        onSuccess: function () {
          finalizeUpload(tusUpload, completionToken);
        }
      });

      var previousUploads = await tusUpload.findPreviousUploads();
      if (previousUploads.length > 0) {
        tusUpload.resumeFromPreviousUpload(previousUploads[0]);
        if (
          previousUploads[0].metadata &&
          typeof previousUploads[0].metadata.token === 'string' &&
          previousUploads[0].metadata.token.trim() !== ''
        ) {
          completionToken = previousUploads[0].metadata.token.trim();
        }
        setStatus(uploadStatus, '检测到可续传记录，正在继续上传...', 'warn');
      }
      tusUpload.start();
    } catch (err) {
      setStatus(uploadStatus, '上传初始化失败: ' + err.message, 'error');
      uploadBtn.disabled = false;
    }
  }

  async function finalizeUpload(tusUpload, uploadToken) {
    try {
      var uploadURL = tusUpload.url || '';
      var uploadID = uploadURL.substring(uploadURL.lastIndexOf('/') + 1);
      var tokenForComplete = (uploadToken || '').trim();
      var visibility = uploadVisibility.value === 'private' ? 'private' : 'public';
      var privatePassword = downloadPasswordInput.value.trim();
      var completeData = null;

      try {
        completeData = await requestUploadComplete(uploadID, tokenForComplete, visibility, privatePassword);
      } catch (err) {
        var msg = String((err && err.message) || err || '');
        if (
          /upload token does not match this upload/i.test(msg) &&
          uploadURL
        ) {
          var tokenFromHead = await loadUploadTokenFromTusHead(uploadURL);
          if (tokenFromHead && tokenFromHead !== tokenForComplete) {
            completeData = await requestUploadComplete(uploadID, tokenFromHead, visibility, privatePassword);
            setStatus(uploadStatus, '上传完成，已自动修复续传 token 并生成分享信息。', 'ok');
          } else {
            throw err;
          }
        } else {
          throw err;
        }
      }

      var absoluteLink = toAbsoluteURL(completeData.downloadUrl);
      shareCodeValue.textContent = completeData.shareCode;
      shareLinkValue.value = absoluteLink;
      expiresAtValue.textContent = completeData.expiresAt;
      var finalPassword = completeData.downloadPassword || privatePassword;
      downloadPasswordValue.textContent = finalPassword || '-';
      uploadResult.hidden = false;

      currentShare = {
        shareCode: completeData.shareCode,
        downloadUrl: completeData.downloadUrl,
        fileName: selectedFile ? selectedFile.name : 'download.bin',
        size: selectedFile ? selectedFile.size : 0,
        expiresAt: completeData.expiresAt,
        requiresPassword: !!completeData.requiresPassword,
        downloadPassword: finalPassword
      };
      shareCodeInput.value = completeData.shareCode;
      downloadPasswordQueryInput.value = finalPassword || '';
      downloadBtn.disabled = false;

      setProgress(uploadProgressTrack, uploadProgressFill, uploadProgressText, selectedFile.size, selectedFile.size);
      if (!uploadStatus.classList.contains('ok')) {
        setStatus(uploadStatus, '上传完成，可复制分享码或直接到右侧下载。', 'ok');
      }
    } catch (err) {
      setStatus(uploadStatus, '上传完成，但生成分享信息失败: ' + err.message, 'error');
    } finally {
      uploadBtn.disabled = false;
    }
  }

  async function requestUploadComplete(uploadID, uploadToken, visibility, downloadPassword) {
    var completeRes = await fetch(BASE + '/api/upload/complete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        uploadId: uploadID,
        uploadToken: uploadToken,
        visibility: visibility,
        downloadPassword: downloadPassword
      })
    });
    var completeData = await readJSON(completeRes);
    if (!completeRes.ok) {
      throw new Error((completeData && completeData.error) || '生成分享码失败');
    }
    return completeData;
  }

  async function loadUploadTokenFromTusHead(uploadURL) {
    var headRes = await fetch(uploadURL, {
      method: 'HEAD',
      headers: { 'Tus-Resumable': '1.0.0' }
    });
    if (!headRes.ok) {
      throw new Error('读取续传元数据失败: HTTP ' + headRes.status);
    }
    return parseTokenFromUploadMetadata(headRes.headers.get('Upload-Metadata') || '');
  }

  async function unlockShare(code, privatePassword) {
    var res = await fetch(BASE + '/api/share/' + encodeURIComponent(code) + '/unlock', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ downloadPassword: privatePassword })
    });
    var data = await readJSON(res);
    if (!res.ok) {
      throw new Error((data && data.error) || '解锁失败');
    }
    return data;
  }

  function parseTokenFromUploadMetadata(headerValue) {
    if (!headerValue) {
      return '';
    }

    var items = headerValue.split(',');
    for (var i = 0; i < items.length; i += 1) {
      var raw = items[i].trim();
      if (!raw) {
        continue;
      }
      var sep = raw.indexOf(' ');
      if (sep <= 0) {
        continue;
      }
      var key = raw.slice(0, sep).trim();
      var b64 = raw.slice(sep + 1).trim();
      if (key !== 'token' || !b64) {
        continue;
      }
      try {
        return atob(b64);
      } catch (_ignore) {
        return '';
      }
    }
    return '';
  }

  async function queryShare() {
    var code = shareCodeInput.value.trim();
    if (!code) {
      setStatus(downloadStatus, '请输入分享码。', 'error');
      return;
    }

    queryBtn.disabled = true;
    downloadBtn.disabled = true;
    setStatus(downloadStatus, '正在查询文件信息...', 'warn');

    try {
      var res = await fetch(BASE + '/api/share/' + encodeURIComponent(code));
      var data = await readJSON(res);
      if (!res.ok) {
        throw new Error((data && data.error) || '查询失败');
      }

      currentShare = data;
      if (data.requiresPassword) {
        currentShare.downloadPassword = downloadPasswordQueryInput.value.trim();
        downloadFileMeta.innerHTML =
          '<strong>类型:</strong> 私密分享' +
          '<br><strong>状态:</strong> 请输入下载口令后解锁' +
          '<br><strong>过期时间:</strong> ' + escapeHTML(data.expiresAt);
        setStatus(downloadStatus, '私密分享已识别，请输入下载口令后点击“开始下载”。', 'warn');
      } else {
        downloadFileMeta.innerHTML =
          '<strong>文件:</strong> ' + escapeHTML(data.fileName) +
          '<br><strong>大小:</strong> ' + formatBytes(data.size) +
          '<br><strong>过期时间:</strong> ' + escapeHTML(data.expiresAt);
        setStatus(downloadStatus, '文件信息已就绪，点击“开始下载”。', 'ok');
      }

      resetProgress(downloadProgressTrack, downloadProgressFill, downloadProgressText, '等待下载');
      downloadBtn.disabled = false;
    } catch (err) {
      currentShare = null;
      downloadFileMeta.textContent = '尚未查询文件';
      setStatus(downloadStatus, '查询失败: ' + err.message, 'error');
    } finally {
      queryBtn.disabled = false;
    }
  }

  async function startDownload() {
    if (!currentShare) {
      await queryShare();
      if (!currentShare) {
        return;
      }
    }

    downloadBtn.disabled = true;
    setStatus(downloadStatus, '准备下载中...', 'warn');
    resetProgress(downloadProgressTrack, downloadProgressFill, downloadProgressText, '准备下载');

    var code = (currentShare.shareCode || shareCodeInput.value || '').trim();
    var privatePassword = (currentShare.downloadPassword || downloadPasswordQueryInput.value || '').trim();

    if (currentShare.requiresPassword && !currentShare.downloadUrl) {
      if (!privatePassword) {
        setStatus(downloadStatus, '该分享需要下载口令，请先输入。', 'error');
        downloadBtn.disabled = false;
        return;
      }
      var unlocked = await unlockShare(code, privatePassword);
      currentShare = unlocked;
      currentShare.downloadPassword = privatePassword;
      downloadFileMeta.innerHTML =
        '<strong>文件:</strong> ' + escapeHTML(unlocked.fileName) +
        '<br><strong>大小:</strong> ' + formatBytes(unlocked.size) +
        '<br><strong>过期时间:</strong> ' + escapeHTML(unlocked.expiresAt);
      setStatus(downloadStatus, '口令校验通过，开始下载...', 'warn');
    }

    var url = currentShare.downloadUrl || (BASE + '/download/' + encodeURIComponent(code));
    var downloadHeaders = {};
    if (currentShare.requiresPassword) {
      if (!privatePassword) {
        setStatus(downloadStatus, '该分享需要下载口令，请先输入。', 'error');
        downloadBtn.disabled = false;
        return;
      }
      downloadHeaders['X-Download-Password'] = privatePassword;
    }

    try {
      var response = await fetch(url, { headers: downloadHeaders });
      if (!response.ok) {
        var errorText = await tryReadText(response);
        throw new Error(errorText || '下载请求失败');
      }
      if (!response.body) {
        throw new Error('浏览器不支持流式读取下载内容');
      }

      var filename =
        parseFilename(response.headers.get('Content-Disposition')) ||
        currentShare.fileName ||
        ('download-' + (code || 'file'));

      var contentType = response.headers.get('Content-Type') || 'application/octet-stream';
      var total = parseContentLength(response.headers.get('Content-Length'), currentShare.size);

      if (canUseStreamSave()) {
        try {
          await downloadWithStreamSave(response.body, filename, total, function (done, sum) {
            setProgress(downloadProgressTrack, downloadProgressFill, downloadProgressText, done, sum);
          });
          setStatus(downloadStatus, '下载完成（流式写盘）。', 'ok');
        } catch (err) {
          if (isAbortError(err)) {
            setStatus(downloadStatus, '已取消下载。', 'warn');
            return;
          }

          setStatus(downloadStatus, '流式保存不可用，自动切换兼容下载...', 'warn');
          var fallbackResponse = await fetch(url, { headers: downloadHeaders });
          if (!fallbackResponse.ok || !fallbackResponse.body) {
            throw new Error('兼容下载初始化失败');
          }
          var fallbackTotal = parseContentLength(fallbackResponse.headers.get('Content-Length'), currentShare.size);
          await downloadWithMemoryFallback(fallbackResponse.body, filename, contentType, fallbackTotal, function (done2, sum2) {
            setProgress(downloadProgressTrack, downloadProgressFill, downloadProgressText, done2, sum2);
          });
          setStatus(downloadStatus, '下载完成（兼容模式）。', 'ok');
        }
      } else {
        await downloadWithMemoryFallback(response.body, filename, contentType, total, function (done3, sum3) {
          setProgress(downloadProgressTrack, downloadProgressFill, downloadProgressText, done3, sum3);
        });
        setStatus(downloadStatus, '下载完成（兼容模式）。', 'ok');
      }
    } catch (err) {
      setStatus(downloadStatus, '下载失败: ' + err.message, 'error');
    } finally {
      downloadBtn.disabled = false;
    }
  }

  function canUseStreamSave() {
    return (
      typeof window.showSaveFilePicker === 'function' &&
      typeof window.WritableStream !== 'undefined' &&
      typeof window.ReadableStream !== 'undefined'
    );
  }

  async function downloadWithStreamSave(body, fileName, total, onProgress) {
    var fileHandle = await window.showSaveFilePicker({
      suggestedName: fileName,
      types: [{ description: 'File', accept: { '*/*': ['.*'] } }]
    });

    var writable = await fileHandle.createWritable();
    var reader = body.getReader();
    var loaded = 0;

    try {
      while (true) {
        var part = await reader.read();
        if (part.done) {
          break;
        }
        if (part.value) {
          await writable.write(part.value);
          loaded += part.value.byteLength;
          onProgress(loaded, total);
        }
      }
      await writable.close();
    } catch (err) {
      try {
        await writable.abort();
      } catch (_ignore) {}
      throw err;
    }
  }

  async function downloadWithMemoryFallback(body, fileName, mimeType, total, onProgress) {
    var reader = body.getReader();
    var chunks = [];
    var loaded = 0;

    while (true) {
      var part = await reader.read();
      if (part.done) {
        break;
      }
      if (part.value) {
        chunks.push(part.value);
        loaded += part.value.byteLength;
        onProgress(loaded, total);
      }
    }

    var blob = new Blob(chunks, { type: mimeType });
    var blobURL = URL.createObjectURL(blob);
    var a = document.createElement('a');
    a.href = blobURL;
    a.download = fileName;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(function () {
      URL.revokeObjectURL(blobURL);
    }, 4000);
  }

  function setProgress(track, fill, textNode, loaded, total) {
    loaded = Number(loaded) || 0;
    total = Number(total) || 0;

    if (total > 0) {
      track.classList.remove('indeterminate');
      var pct = Math.min(100, (loaded / total) * 100);
      fill.style.width = pct.toFixed(2) + '%';
      textNode.textContent = pct.toFixed(2) + '% · ' + formatBytes(loaded) + ' / ' + formatBytes(total);
      return;
    }

    track.classList.add('indeterminate');
    textNode.textContent = formatBytes(loaded) + ' · 总大小未知';
  }

  function resetProgress(track, fill, textNode, label) {
    track.classList.remove('indeterminate');
    fill.style.width = '0%';
    textNode.textContent = label;
  }

  function setStatus(el, message, type) {
    el.textContent = message;
    el.className = 'status';
    if (type) {
      el.classList.add(type);
    }
  }

  async function copyText(value) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(value);
    }

    var area = document.createElement('textarea');
    area.value = value;
    area.setAttribute('readonly', 'readonly');
    area.style.position = 'fixed';
    area.style.top = '-9999px';
    document.body.appendChild(area);
    area.select();
    var ok = document.execCommand('copy');
    area.remove();
    if (!ok) {
      throw new Error('浏览器复制接口不可用');
    }
  }

  async function readJSON(response) {
    var text = await response.text();
    if (!text) {
      return null;
    }
    try {
      return JSON.parse(text);
    } catch (_ignore) {
      return null;
    }
  }

  async function tryReadText(response) {
    try {
      return await response.text();
    } catch (_ignore) {
      return '';
    }
  }

  function parseContentLength(headerValue, fallback) {
    var n = Number(headerValue || 0);
    if (Number.isFinite(n) && n > 0) {
      return n;
    }
    var fb = Number(fallback || 0);
    if (Number.isFinite(fb) && fb > 0) {
      return fb;
    }
    return 0;
  }

  function parseFilename(contentDisposition) {
    if (!contentDisposition) {
      return '';
    }

    var utf8Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
    if (utf8Match && utf8Match[1]) {
      try {
        return decodeURIComponent(utf8Match[1]);
      } catch (_ignore) {
        return utf8Match[1];
      }
    }

    var basicMatch = contentDisposition.match(/filename="?([^";]+)"?/i);
    return basicMatch && basicMatch[1] ? basicMatch[1] : '';
  }

  function toAbsoluteURL(url) {
    try {
      return new URL(url, location.origin).toString();
    } catch (_ignore) {
      return url;
    }
  }

  function formatBytes(size) {
    var num = Number(size || 0);
    if (!Number.isFinite(num) || num < 0) {
      return '0 B';
    }
    var units = ['B', 'KB', 'MB', 'GB', 'TB'];
    var i = 0;
    while (num >= 1024 && i < units.length - 1) {
      num = num / 1024;
      i += 1;
    }
    return num.toFixed(i === 0 ? 0 : 2) + ' ' + units[i];
  }

  function escapeHTML(raw) {
    return String(raw || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function isAbortError(err) {
    return !!(err && (err.name === 'AbortError' || /abort/i.test(String(err.message || ''))));
  }
})();
</script>
</body>
</html>`
