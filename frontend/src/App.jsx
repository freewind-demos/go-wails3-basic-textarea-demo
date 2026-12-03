import { useCallback, useEffect, useState } from "react";
// Call 是 Wails 运行时的调用入口：用它按名字调用 Go 服务的方法。
import { Call } from "@wailsio/runtime";

// 初始统计值，和 Go 里空文本的结果一致，避免首帧闪一下。
const EMPTY = { characters: 0, lines: 0, words: 0, bytes: 0 };

export default function App() {
  // 文本内容放在 React state 里，同时作为 textarea 的受控值。
  const [text, setText] = useState("");
  // stats 就是 Go 返回的那份统计结果。
  const [stats, setStats] = useState(EMPTY);

  // 调一次 Go：名字格式是「包名.服务名.方法名」。
  const analyze = useCallback(async (value) => {
    const result = await Call.ByName("main.TextService.Analyze", value);
    setStats(result);
  }, []);

  // 首次渲染也算一次，保证初始状态来自 Go 而不是前端猜的。
  useEffect(() => {
    analyze("");
  }, [analyze]);

  // 每次输入都同步到 Go，用本地 IPC，延迟可以忽略。
  const handleChange = (event) => {
    const value = event.target.value;
    setText(value);
    analyze(value);
  };

  return (
    <main className="editor">
      <textarea
        className="editor-input"
        placeholder="随便写点什么…"
        value={text}
        onChange={handleChange}
        autoFocus
      />

      <footer className="editor-stats">
        <Stat label="字符" value={stats.characters} />
        <Stat label="行" value={stats.lines} />
        <Stat label="单词" value={stats.words} />
        <Stat label="字节" value={stats.bytes} />
      </footer>
    </main>
  );
}

// 单个统计项：只显示标签和数字，不加解释文字。
function Stat({ label, value }) {
  return (
    <div className="stat">
      <span className="stat-label">{label}</span>
      <span className="stat-value">{value}</span>
    </div>
  );
}