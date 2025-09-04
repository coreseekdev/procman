当前项目 允许 通过 session_key 在 web socket 已经关闭的情况下，重新恢复 pyt 到 xterm.js 中，但是，存在光标位置恢复的问题

nzinfo@nzinfo-wj:/tmp/procman$ cat abc
uuuaaaaaeeeiddd;;;a
nzinfo@nzinfo-wj:/tmp/procman$ vim abc
nzinfo@nzinfo-wj:/tmp/procman$ ls
abc  abc.txt  als  logs
nzinfo@nzinfo-wj:/tmp/procman$ =2RR0;276;0c10;rgb:0000/ffff/000011;rgb:1a1a/1a1a/1a1a12;2$y^C
nzinfo@nzinfo-wj:/tmp/procman$ 2RR0;276;0c10;rgb:8b8b/9d9d/c3c311;rgb:0b0b/1414/161612;2$y


形如 2RR0;276;0c10;rgb:0000/ffff/000011;rgb:1a1a/1a1a/1a1a12;2$y
2RR0;276;0c10;rgb:8b8b/9d9d/c3c311;rgb:0b0b/1414/161612;2$y 都是可能的光标位置（上一个是之前的因为未处理留在上下文中了 后一个是上一次 关闭 websocket 的光标所在位置。

这个原因是 vim 向 pty 查询 cursor 所在的位置，pty 使用文字串做响应。这个序列需要特别识别处理。 

暂时不处理这个 case .