module trueserver/functions

go 1.27.5

//要するにこれは.gitみたいなもんで、これが書いてる下を一つのモジュールとして扱える。

replace trueserver/data => ../data

require trueserver/data v0.0.0-00010101000000-000000000000
