// 把 text/event-stream 的分块响应还原成 data 帧。学生对话与教师对话共用这一份，
// 避免两处各写一遍解析、行为慢慢走样。
export function createSSEParser(onEvent) {
  let buffer = '';
  const decoder = new TextDecoder();
  const consume = (block) => {
    for (const line of block.split('\n')) {
      if (!line.startsWith('data:')) continue;
      try {
        onEvent(JSON.parse(line.slice(5).trim()));
      } catch {
        // 单帧坏了不能打断整条流。
      }
    }
  };
  return {
    push(chunk) {
      buffer += decoder.decode(chunk, {stream: true});
      let index;
      while ((index = buffer.indexOf('\n\n')) >= 0) {
        const block = buffer.slice(0, index);
        buffer = buffer.slice(index + 2);
        consume(block);
      }
    },
    flush() {
      const rest = buffer.trim();
      buffer = '';
      if (rest) consume(rest);
    },
  };
}
