// Столбики трафика за 30 дней. Нажали на день: список серверов ниже показывает только его, нажали ещё раз или мимо: снова весь месяц.
// Traffic bars for 30 days. Tap a day to filter the server list below, tap again or outside to return to the whole month.
//
// Сокращено, отдельно не собирается. / Shortened, does not build on its own.

@Composable
fun StatPage(back: () -> Unit) {
    val d = remember { Traffic.last(30) }          // день -> сервер -> (отдано, принято)
    val days = remember(d) {
        (29 downTo 0).map { System.currentTimeMillis() - it * 86_400_000L }.map { t ->
            val v = d[Traffic.key(t)].orEmpty().values
            t to (v.sumOf { it.first } to v.sumOf { it.second })
        }
    }
    var pick by remember { mutableIntStateOf(-1) } // -1: день не выбран
    val byServer = remember(d, pick) {
        val part = if (pick < 0) d.values.toList() else listOf(d[Traffic.key(days[pick].first)].orEmpty())
        part.flatMap { it.entries }
            .groupBy({ it.key }, { it.value.first + it.value.second })
            .mapValues { it.value.sum() }.entries.sortedByDescending { it.value }
    }
    val quiet = remember { MutableInteractionSource() }
    Column(Modifier.fillMaxSize().clickable(quiet, null) { pick = -1 }) {
        Bar(stringResource(R.string.stat), back)
        val most = days.maxOf { it.second.first + it.second.second }.coerceAtLeast(1)
        Row(Modifier.fillMaxWidth().height(150.dp), Arrangement.spacedBy(3.dp), Alignment.Bottom) {
            days.forEachIndexed { i, x ->
                val part = (x.second.first + x.second.second).toFloat() / most
                Box(Modifier.weight(1f).fillMaxHeight().clickable { pick = if (pick == i) -1 else i }, Alignment.BottomCenter) {
                    Box(
                        Modifier.fillMaxWidth().fillMaxHeight(part.coerceIn(.01f, 1f)).background(
                            if (i == pick || pick < 0) Accent else Accent.copy(alpha = .5f),
                            RoundedCornerShape(topStart = 3.dp, topEnd = 3.dp)
                        )
                    )
                }
            }
        }
        Servers(byServer)
    }
}
