# Code samples / Фрагменты кода

Real code from Connect, shortened so that each piece reads on its own. They do not build and there is no way to assemble the program from them. Comments are mostly in Russian, as in the project.

Настоящий код Connect, сокращённый так, чтобы каждый кусок читался отдельно. Они не собираются, и программу из них не сложить.

| File | About / О чём |
|---|---|
| [line_choice.go](line_choice.go) | one connection over two providers: where to send the next chunk / одно соединение через двух провайдеров: куда послать следующий кусок |
| [reorder.go](reorder.go) | putting chunks back in order without letting one stream eat the memory / сборка кусков по порядку, при которой один поток не съест всю память |
| [virtual_line_test.go](virtual_line_test.go) | a fake provider line for tests, with speed, delay and a cable that can be pulled out / поддельная линия для тестов: скорость, задержка и кабель, который можно выдернуть |
| [credential.go](credential.go) | how two devices trust each other without internet / как два устройства доверяют друг другу без интернета |
| [TrafficChart.kt](TrafficChart.kt) | the traffic chart on Android / график трафика на Android |

[LICENSE](../LICENSE): viewing only / только для ознакомления.
