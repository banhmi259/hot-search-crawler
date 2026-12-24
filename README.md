# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-24 23:56**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [金晨 午餐肉怎么这么像假的](https://s.weibo.com/weibo?q=%E9%87%91%E6%99%A8+%E5%8D%88%E9%A4%90%E8%82%89%E6%80%8E%E4%B9%88%E8%BF%99%E4%B9%88%E5%83%8F%E5%81%87%E7%9A%84) — 914万 · 爆
2. [刘强东父母双手冻红给员工煮饺子](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%BC%BA%E4%B8%9C%E7%88%B6%E6%AF%8D%E5%8F%8C%E6%89%8B%E5%86%BB%E7%BA%A2%E7%BB%99%E5%91%98%E5%B7%A5%E7%85%AE%E9%A5%BA%E5%AD%90%23) — 116.4万 · 热
3. [Anthropic收书85万公斤](https://s.weibo.com/weibo?q=Anthropic%E6%94%B6%E4%B9%A685%E4%B8%87%E5%85%AC%E6%96%A4) — 115.7万 · 新
4. [难怪女明星无论多瘦脸都是饱满的](https://s.weibo.com/weibo?q=%23%E9%9A%BE%E6%80%AA%E5%A5%B3%E6%98%8E%E6%98%9F%E6%97%A0%E8%AE%BA%E5%A4%9A%E7%98%A6%E8%84%B8%E9%83%BD%E6%98%AF%E9%A5%B1%E6%BB%A1%E7%9A%84%23) — 115.1万 · 热
5. [张萌把白小纯护在身后](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E8%90%8C%E6%8A%8A%E7%99%BD%E5%B0%8F%E7%BA%AF%E6%8A%A4%E5%9C%A8%E8%BA%AB%E5%90%8E%23) — 109.5万 · 新
6. [东宫 嫁金钗](https://s.weibo.com/weibo?q=%E4%B8%9C%E5%AE%AB+%E5%AB%81%E9%87%91%E9%92%97) — 84.1万 · 热
7. [卫健局介入15岁少年做CT摔落后身亡](https://s.weibo.com/weibo?q=%23%E5%8D%AB%E5%81%A5%E5%B1%80%E4%BB%8B%E5%85%A515%E5%B2%81%E5%B0%91%E5%B9%B4%E5%81%9ACT%E6%91%94%E8%90%BD%E5%90%8E%E8%BA%AB%E4%BA%A1%23) — 83.7万 · 新
8. [Anthropic宣布将对人类实施知识禁运](https://s.weibo.com/weibo?q=%23Anthropic%E5%AE%A3%E5%B8%83%E5%B0%86%E5%AF%B9%E4%BA%BA%E7%B1%BB%E5%AE%9E%E6%96%BD%E7%9F%A5%E8%AF%86%E7%A6%81%E8%BF%90%23) — 77.6万
9. [何以中国长城脊梁](https://s.weibo.com/weibo?q=%23%E4%BD%95%E4%BB%A5%E4%B8%AD%E5%9B%BD%E9%95%BF%E5%9F%8E%E8%84%8A%E6%A2%81%23) — 67.6万 · 新
10. [今年以旧换新惠及超3亿人次](https://s.weibo.com/weibo?q=%23%E4%BB%8A%E5%B9%B4%E4%BB%A5%E6%97%A7%E6%8D%A2%E6%96%B0%E6%83%A0%E5%8F%8A%E8%B6%853%E4%BA%BF%E4%BA%BA%E6%AC%A1%23) — 64.9万
11. [让世界看见我们的节日](https://s.weibo.com/weibo?q=%23%E8%AE%A9%E4%B8%96%E7%95%8C%E7%9C%8B%E8%A7%81%E6%88%91%E4%BB%AC%E7%9A%84%E8%8A%82%E6%97%A5%23) — 63.7万
12. [以制度确定性提振民企信心](https://s.weibo.com/weibo?q=%23%E4%BB%A5%E5%88%B6%E5%BA%A6%E7%A1%AE%E5%AE%9A%E6%80%A7%E6%8F%90%E6%8C%AF%E6%B0%91%E4%BC%81%E4%BF%A1%E5%BF%83%23) — 61.6万
13. [新绛爆炸当班15人已救出9人](https://s.weibo.com/weibo?q=%E6%96%B0%E7%BB%9B%E7%88%86%E7%82%B8%E5%BD%93%E7%8F%AD15%E4%BA%BA%E5%B7%B2%E6%95%91%E5%87%BA9%E4%BA%BA) — 58.8万 · 新
14. [山西化工厂爆炸威力非常大](https://s.weibo.com/weibo?q=%23%E5%B1%B1%E8%A5%BF%E5%8C%96%E5%B7%A5%E5%8E%82%E7%88%86%E7%82%B8%E5%A8%81%E5%8A%9B%E9%9D%9E%E5%B8%B8%E5%A4%A7%23) — 57万
15. [杜兰特回应詹姆斯声明](https://s.weibo.com/weibo?q=%23%E6%9D%9C%E5%85%B0%E7%89%B9%E5%9B%9E%E5%BA%94%E8%A9%B9%E5%A7%86%E6%96%AF%E5%A3%B0%E6%98%8E%23) — 53.4万 · 新
16. [女子吐槽婆婆不听劝用洗衣机烘酸菜](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E5%90%90%E6%A7%BD%E5%A9%86%E5%A9%86%E4%B8%8D%E5%90%AC%E5%8A%9D%E7%94%A8%E6%B4%97%E8%A1%A3%E6%9C%BA%E7%83%98%E9%85%B8%E8%8F%9C%23) — 51.3万 · 新
17. [追觅再获巨额贷款](https://s.weibo.com/weibo?q=%23%E8%BF%BD%E8%A7%85%E5%86%8D%E8%8E%B7%E5%B7%A8%E9%A2%9D%E8%B4%B7%E6%AC%BE%23) — 51.2万 · 新
18. [厉娜向许飞道歉拥抱和解](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C%E5%90%91%E8%AE%B8%E9%A3%9E%E9%81%93%E6%AD%89%E6%8B%A5%E6%8A%B1%E5%92%8C%E8%A7%A3) — 50.6万 · 综艺
19. [山西运城一厂区爆炸](https://s.weibo.com/weibo?q=%23%E5%B1%B1%E8%A5%BF%E8%BF%90%E5%9F%8E%E4%B8%80%E5%8E%82%E5%8C%BA%E7%88%86%E7%82%B8%23) — 47.4万 · 热
20. [美国网红香港插队被经理硬怼](https://s.weibo.com/weibo?q=%E7%BE%8E%E5%9B%BD%E7%BD%91%E7%BA%A2%E9%A6%99%E6%B8%AF%E6%8F%92%E9%98%9F%E8%A2%AB%E7%BB%8F%E7%90%86%E7%A1%AC%E6%80%BC) — 44.2万
21. [辛芷蕾发现节目组用自己车的反应](https://s.weibo.com/weibo?q=%23%E8%BE%9B%E8%8A%B7%E8%95%BE%E5%8F%91%E7%8E%B0%E8%8A%82%E7%9B%AE%E7%BB%84%E7%94%A8%E8%87%AA%E5%B7%B1%E8%BD%A6%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 43.5万 · 综艺
22. [后会友期下期预告尺度好大](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E4%B8%8B%E6%9C%9F%E9%A2%84%E5%91%8A%E5%B0%BA%E5%BA%A6%E5%A5%BD%E5%A4%A7%23) — 43.4万 · 新
23. [红果短剧严管AI短剧](https://s.weibo.com/weibo?q=%E7%BA%A2%E6%9E%9C%E7%9F%AD%E5%89%A7%E4%B8%A5%E7%AE%A1AI%E7%9F%AD%E5%89%A7) — 42.5万
24. [新绛化工厂爆炸现场航拍画面](https://s.weibo.com/weibo?q=%23%E6%96%B0%E7%BB%9B%E5%8C%96%E5%B7%A5%E5%8E%82%E7%88%86%E7%82%B8%E7%8E%B0%E5%9C%BA%E8%88%AA%E6%8B%8D%E7%94%BB%E9%9D%A2%23) — 42.2万 · 新
25. [许飞卖掉了写给厉娜的歌](https://s.weibo.com/weibo?q=%23%E8%AE%B8%E9%A3%9E%E5%8D%96%E6%8E%89%E4%BA%86%E5%86%99%E7%BB%99%E5%8E%89%E5%A8%9C%E7%9A%84%E6%AD%8C%23) — 37.2万 · 新
26. [后会友期大结局集体破防](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E5%A4%A7%E7%BB%93%E5%B1%80%E9%9B%86%E4%BD%93%E7%A0%B4%E9%98%B2%23) — 34.9万 · 综艺
27. [反人类暴行豆瓣2026评分最高华语剧集](https://s.weibo.com/weibo?q=%E5%8F%8D%E4%BA%BA%E7%B1%BB%E6%9A%B4%E8%A1%8C%E8%B1%86%E7%93%A32026%E8%AF%84%E5%88%86%E6%9C%80%E9%AB%98%E5%8D%8E%E8%AF%AD%E5%89%A7%E9%9B%86) — 34.6万 · 新
28. [参加2027春晚彩排的明星](https://s.weibo.com/weibo?q=%23%E5%8F%82%E5%8A%A02027%E6%98%A5%E6%99%9A%E5%BD%A9%E6%8E%92%E7%9A%84%E6%98%8E%E6%98%9F%23) — 32.9万 · 晚会
29. [赵丽颖正高职称公示期满](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E6%AD%A3%E9%AB%98%E8%81%8C%E7%A7%B0%E5%85%AC%E7%A4%BA%E6%9C%9F%E6%BB%A1%23) — 32.8万 · 新
30. [丈夫裸辞半年妻子想离婚却离不起](https://s.weibo.com/weibo?q=%E4%B8%88%E5%A4%AB%E8%A3%B8%E8%BE%9E%E5%8D%8A%E5%B9%B4%E5%A6%BB%E5%AD%90%E6%83%B3%E7%A6%BB%E5%A9%9A%E5%8D%B4%E7%A6%BB%E4%B8%8D%E8%B5%B7) — 32.5万 · 热
31. [沈阳保洁大叔广告接到手软](https://s.weibo.com/weibo?q=%23%E6%B2%88%E9%98%B3%E4%BF%9D%E6%B4%81%E5%A4%A7%E5%8F%94%E5%B9%BF%E5%91%8A%E6%8E%A5%E5%88%B0%E6%89%8B%E8%BD%AF%23) — 32.3万 · 热
32. [金靖说不去拍戏可能连配角都保不住了](https://s.weibo.com/weibo?q=%23%E9%87%91%E9%9D%96%E8%AF%B4%E4%B8%8D%E5%8E%BB%E6%8B%8D%E6%88%8F%E5%8F%AF%E8%83%BD%E8%BF%9E%E9%85%8D%E8%A7%92%E9%83%BD%E4%BF%9D%E4%B8%8D%E4%BD%8F%E4%BA%86%23) — 32万 · 热
33. [A股 芯片](https://s.weibo.com/weibo?q=A%E8%82%A1+%E8%8A%AF%E7%89%87) — 31.7万
34. [赵丽颖一级演员](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E4%B8%80%E7%BA%A7%E6%BC%94%E5%91%98%23) — 31.7万 · 热
35. [白小纯回复张萌6个收到](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%9B%9E%E5%A4%8D%E5%BC%A0%E8%90%8C6%E4%B8%AA%E6%94%B6%E5%88%B0%23) — 31.4万 · 新
36. [腾讯QClaw正式停止运营](https://s.weibo.com/weibo?q=%23%E8%85%BE%E8%AE%AFQClaw%E6%AD%A3%E5%BC%8F%E5%81%9C%E6%AD%A2%E8%BF%90%E8%90%A5%23) — 29.9万
37. [东契奇与八村塁相撞受伤](https://s.weibo.com/weibo?q=%23%E4%B8%9C%E5%A5%91%E5%A5%87%E4%B8%8E%E5%85%AB%E6%9D%91%E5%A1%81%E7%9B%B8%E6%92%9E%E5%8F%97%E4%BC%A4%23) — 29.9万 · 新
38. [C罗率队打破50年魔咒夺冠](https://s.weibo.com/weibo?q=C%E7%BD%97%E7%8E%87%E9%98%9F%E6%89%93%E7%A0%B450%E5%B9%B4%E9%AD%94%E5%92%92%E5%A4%BA%E5%86%A0) — 29.9万 · 新
39. [官方否认明星赵丽颖获评一级演员](https://s.weibo.com/weibo?q=%23%E5%AE%98%E6%96%B9%E5%90%A6%E8%AE%A4%E6%98%8E%E6%98%9F%E8%B5%B5%E4%B8%BD%E9%A2%96%E8%8E%B7%E8%AF%84%E4%B8%80%E7%BA%A7%E6%BC%94%E5%91%98%23) — 29.9万 · 沸
40. [长津湖](https://s.weibo.com/weibo?q=%E9%95%BF%E6%B4%A5%E6%B9%96) — 29.7万 · 新
41. [易立竞 谈恋爱才叫第三者](https://s.weibo.com/weibo?q=%E6%98%93%E7%AB%8B%E7%AB%9E+%E8%B0%88%E6%81%8B%E7%88%B1%E6%89%8D%E5%8F%AB%E7%AC%AC%E4%B8%89%E8%80%85) — 29.7万 · 新
42. [金靖说张凌赫到最后还在帮她想办法](https://s.weibo.com/weibo?q=%23%E9%87%91%E9%9D%96%E8%AF%B4%E5%BC%A0%E5%87%8C%E8%B5%AB%E5%88%B0%E6%9C%80%E5%90%8E%E8%BF%98%E5%9C%A8%E5%B8%AE%E5%A5%B9%E6%83%B3%E5%8A%9E%E6%B3%95%23) — 29.6万
43. [辽宁一渔船翻扣7人失联](https://s.weibo.com/weibo?q=%23%E8%BE%BD%E5%AE%81%E4%B8%80%E6%B8%94%E8%88%B9%E7%BF%BB%E6%89%A37%E4%BA%BA%E5%A4%B1%E8%81%94%23) — 29.6万 · 新
44. [赵丽颖家小宣宝致歉说明](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E5%AE%B6%E5%B0%8F%E5%AE%A3%E5%AE%9D%E8%87%B4%E6%AD%89%E8%AF%B4%E6%98%8E%23) — 29.5万 · 新
45. [今天是鬼怪新娘去世的日子](https://s.weibo.com/weibo?q=%23%E4%BB%8A%E5%A4%A9%E6%98%AF%E9%AC%BC%E6%80%AA%E6%96%B0%E5%A8%98%E5%8E%BB%E4%B8%96%E7%9A%84%E6%97%A5%E5%AD%90%23) — 29.4万 · 新
46. [所谓经济寒冬论是流感病毒](https://s.weibo.com/weibo?q=%E6%89%80%E8%B0%93%E7%BB%8F%E6%B5%8E%E5%AF%92%E5%86%AC%E8%AE%BA%E6%98%AF%E6%B5%81%E6%84%9F%E7%97%85%E6%AF%92) — 29.3万 · 新
47. [白小纯问易立竞你来这里是干嘛](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E9%97%AE%E6%98%93%E7%AB%8B%E7%AB%9E%E4%BD%A0%E6%9D%A5%E8%BF%99%E9%87%8C%E6%98%AF%E5%B9%B2%E5%98%9B%23) — 29.3万 · 新
48. [中国短剧把老外看破防了](https://s.weibo.com/weibo?q=%E4%B8%AD%E5%9B%BD%E7%9F%AD%E5%89%A7%E6%8A%8A%E8%80%81%E5%A4%96%E7%9C%8B%E7%A0%B4%E9%98%B2%E4%BA%86) — 29.2万 · 新
49. [Oo33的鸽](https://s.weibo.com/weibo?q=%23Oo33%E7%9A%84%E9%B8%BD%23) — 29.2万
50. [副省长主动投案降为副处再次被查](https://s.weibo.com/weibo?q=%23%E5%89%AF%E7%9C%81%E9%95%BF%E4%B8%BB%E5%8A%A8%E6%8A%95%E6%A1%88%E9%99%8D%E4%B8%BA%E5%89%AF%E5%A4%84%E5%86%8D%E6%AC%A1%E8%A2%AB%E6%9F%A5%23) — 28.8万 · 新

### 抖音

1. [今晚24时油价将下调](https://www.douyin.com/search/%E4%BB%8A%E6%99%9A24%E6%97%B6%E6%B2%B9%E4%BB%B7%E5%B0%86%E4%B8%8B%E8%B0%83) — 1211.7万
2. [人民日报：“经济寒冬论”是流感病毒](https://www.douyin.com/search/%E4%BA%BA%E6%B0%91%E6%97%A5%E6%8A%A5%EF%BC%9A%E2%80%9C%E7%BB%8F%E6%B5%8E%E5%AF%92%E5%86%AC%E8%AE%BA%E2%80%9D%E6%98%AF%E6%B5%81%E6%84%9F%E7%97%85%E6%AF%92) — 1161.7万
3. [巴西就迫害9名中国公民正式道歉](https://www.douyin.com/search/%E5%B7%B4%E8%A5%BF%E5%B0%B1%E8%BF%AB%E5%AE%B39%E5%90%8D%E4%B8%AD%E5%9B%BD%E5%85%AC%E6%B0%91%E6%AD%A3%E5%BC%8F%E9%81%93%E6%AD%89) — 1161.7万
4. [山西新绛一化工厂爆炸5人失联](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E6%96%B0%E7%BB%9B%E4%B8%80%E5%8C%96%E5%B7%A5%E5%8E%82%E7%88%86%E7%82%B85%E4%BA%BA%E5%A4%B1%E8%81%94) — 1157.2万
5. [利雅得胜利夺得沙超杯冠军](https://www.douyin.com/search/%E5%88%A9%E9%9B%85%E5%BE%97%E8%83%9C%E5%88%A9%E5%A4%BA%E5%BE%97%E6%B2%99%E8%B6%85%E6%9D%AF%E5%86%A0%E5%86%9B) — 1154.9万
6. [杜兰特率火箭大胜76人](https://www.douyin.com/search/%E6%9D%9C%E5%85%B0%E7%89%B9%E7%8E%87%E7%81%AB%E7%AE%AD%E5%A4%A7%E8%83%9C76%E4%BA%BA) — 1151.8万
7. [山西新绛爆炸至少造成2人死亡](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E6%96%B0%E7%BB%9B%E7%88%86%E7%82%B8%E8%87%B3%E5%B0%91%E9%80%A0%E6%88%902%E4%BA%BA%E6%AD%BB%E4%BA%A1) — 1145万
8. [人工智能从会答题走向能办事](https://www.douyin.com/search/%E4%BA%BA%E5%B7%A5%E6%99%BA%E8%83%BD%E4%BB%8E%E4%BC%9A%E7%AD%94%E9%A2%98%E8%B5%B0%E5%90%91%E8%83%BD%E5%8A%9E%E4%BA%8B) — 1132.2万
9. [沙超杯决赛吉达国民vs利雅得胜利](https://www.douyin.com/search/%E6%B2%99%E8%B6%85%E6%9D%AF%E5%86%B3%E8%B5%9B%E5%90%89%E8%BE%BE%E5%9B%BD%E6%B0%91vs%E5%88%A9%E9%9B%85%E5%BE%97%E8%83%9C%E5%88%A9) — 1127.8万
10. [以旧换新持续发挥多重效能](https://www.douyin.com/search/%E4%BB%A5%E6%97%A7%E6%8D%A2%E6%96%B0%E6%8C%81%E7%BB%AD%E5%8F%91%E6%8C%A5%E5%A4%9A%E9%87%8D%E6%95%88%E8%83%BD) — 1119万
11. [2026年全年粮食收购量达4亿吨](https://www.douyin.com/search/2026%E5%B9%B4%E5%85%A8%E5%B9%B4%E7%B2%AE%E9%A3%9F%E6%94%B6%E8%B4%AD%E9%87%8F%E8%BE%BE4%E4%BA%BF%E5%90%A8) — 1103.1万
12. [2026年这些纪录被刷新](https://www.douyin.com/search/2026%E5%B9%B4%E8%BF%99%E4%BA%9B%E7%BA%AA%E5%BD%95%E8%A2%AB%E5%88%B7%E6%96%B0) — 1099.1万
13. [北民大四学生回应高速救火](https://www.douyin.com/search/%E5%8C%97%E6%B0%91%E5%A4%A7%E5%9B%9B%E5%AD%A6%E7%94%9F%E5%9B%9E%E5%BA%94%E9%AB%98%E9%80%9F%E6%95%91%E7%81%AB) — 1097.7万
14. [俄乌节日停火正式启动](https://www.douyin.com/search/%E4%BF%84%E4%B9%8C%E8%8A%82%E6%97%A5%E5%81%9C%E7%81%AB%E6%AD%A3%E5%BC%8F%E5%90%AF%E5%8A%A8) — 1089.9万
15. [武切维奇被捕如何影响局势](https://www.douyin.com/search/%E6%AD%A6%E5%88%87%E7%BB%B4%E5%A5%87%E8%A2%AB%E6%8D%95%E5%A6%82%E4%BD%95%E5%BD%B1%E5%93%8D%E5%B1%80%E5%8A%BF) — 1080.4万
16. [LPL联盟之夜](https://www.douyin.com/search/LPL%E8%81%94%E7%9B%9F%E4%B9%8B%E5%A4%9C) — 1058.2万
17. [长春莲花山滑雪场游客伤情稳定](https://www.douyin.com/search/%E9%95%BF%E6%98%A5%E8%8E%B2%E8%8A%B1%E5%B1%B1%E6%BB%91%E9%9B%AA%E5%9C%BA%E6%B8%B8%E5%AE%A2%E4%BC%A4%E6%83%85%E7%A8%B3%E5%AE%9A) — 1041.8万
18. [我的年度美味结算画面](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E7%BE%8E%E5%91%B3%E7%BB%93%E7%AE%97%E7%94%BB%E9%9D%A2) — 1025.6万
19. [重庆原市长胡衡华被双开](https://www.douyin.com/search/%E9%87%8D%E5%BA%86%E5%8E%9F%E5%B8%82%E9%95%BF%E8%83%A1%E8%A1%A1%E5%8D%8E%E8%A2%AB%E5%8F%8C%E5%BC%80) — 953.4万
20. [羽绒服怎么穿得体面又保暖](https://www.douyin.com/search/%E7%BE%BD%E7%BB%92%E6%9C%8D%E6%80%8E%E4%B9%88%E7%A9%BF%E5%BE%97%E4%BD%93%E9%9D%A2%E5%8F%88%E4%BF%9D%E6%9A%96) — 927.4万
21. [俄军72小时攻克奥列霍沃](https://www.douyin.com/search/%E4%BF%84%E5%86%9B72%E5%B0%8F%E6%97%B6%E6%94%BB%E5%85%8B%E5%A5%A5%E5%88%97%E9%9C%8D%E6%B2%83) — 926.6万
22. [起底被罚5亿的在华日企](https://www.douyin.com/search/%E8%B5%B7%E5%BA%95%E8%A2%AB%E7%BD%9A5%E4%BA%BF%E7%9A%84%E5%9C%A8%E5%8D%8E%E6%97%A5%E4%BC%81) — 926.4万
23. [吕德华帮天蚕土豆王者上分](https://www.douyin.com/search/%E5%90%95%E5%BE%B7%E5%8D%8E%E5%B8%AE%E5%A4%A9%E8%9A%95%E5%9C%9F%E8%B1%86%E7%8E%8B%E8%80%85%E4%B8%8A%E5%88%86) — 925万
24. [浙BA苍南81:77再胜宁波晋级](https://www.douyin.com/search/%E6%B5%99BA%E8%8B%8D%E5%8D%9781:77%E5%86%8D%E8%83%9C%E5%AE%81%E6%B3%A2%E6%99%8B%E7%BA%A7) — 923.2万
25. [一条小团团版葬爱家族](https://www.douyin.com/search/%E4%B8%80%E6%9D%A1%E5%B0%8F%E5%9B%A2%E5%9B%A2%E7%89%88%E8%91%AC%E7%88%B1%E5%AE%B6%E6%97%8F) — 919.4万
26. [我再也不愿见你在27年疲惫](https://www.douyin.com/search/%E6%88%91%E5%86%8D%E4%B9%9F%E4%B8%8D%E6%84%BF%E8%A7%81%E4%BD%A0%E5%9C%A827%E5%B9%B4%E7%96%B2%E6%83%AB) — 918.7万
27. [我的年度大小事](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A4%A7%E5%B0%8F%E4%BA%8B) — 914.2万
28. [一颗赤子心去看更大的世界](https://www.douyin.com/search/%E4%B8%80%E9%A2%97%E8%B5%A4%E5%AD%90%E5%BF%83%E5%8E%BB%E7%9C%8B%E6%9B%B4%E5%A4%A7%E7%9A%84%E4%B8%96%E7%95%8C) — 912.5万
29. [定格一张2026绝版照片](https://www.douyin.com/search/%E5%AE%9A%E6%A0%BC%E4%B8%80%E5%BC%A02026%E7%BB%9D%E7%89%88%E7%85%A7%E7%89%87) — 902.4万
30. [让AI给你写一封信](https://www.douyin.com/search/%E8%AE%A9AI%E7%BB%99%E4%BD%A0%E5%86%99%E4%B8%80%E5%B0%81%E4%BF%A1) — 901.1万
31. [2026最会用AI的普通人出现了](https://www.douyin.com/search/2026%E6%9C%80%E4%BC%9A%E7%94%A8AI%E7%9A%84%E6%99%AE%E9%80%9A%E4%BA%BA%E5%87%BA%E7%8E%B0%E4%BA%86) — 899.9万
32. [你一定觉得我坏](https://www.douyin.com/search/%E4%BD%A0%E4%B8%80%E5%AE%9A%E8%A7%89%E5%BE%97%E6%88%91%E5%9D%8F) — 888.7万
33. [山西运城一厂区发生爆炸](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E8%BF%90%E5%9F%8E%E4%B8%80%E5%8E%82%E5%8C%BA%E5%8F%91%E7%94%9F%E7%88%86%E7%82%B8) — 884.1万
34. [Coke杯参赛选手公布](https://www.douyin.com/search/Coke%E6%9D%AF%E5%8F%82%E8%B5%9B%E9%80%89%E6%89%8B%E5%85%AC%E5%B8%83) — 878.9万
35. [雪中动画老黄辞别徐凤年](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E5%8A%A8%E7%94%BB%E8%80%81%E9%BB%84%E8%BE%9E%E5%88%AB%E5%BE%90%E5%87%A4%E5%B9%B4) — 874.4万
36. [网文世界观原来是这么诞生的](https://www.douyin.com/search/%E7%BD%91%E6%96%87%E4%B8%96%E7%95%8C%E8%A7%82%E5%8E%9F%E6%9D%A5%E6%98%AF%E8%BF%99%E4%B9%88%E8%AF%9E%E7%94%9F%E7%9A%84) — 851.8万
37. [喜羊羊与灰太狼的年终回信](https://www.douyin.com/search/%E5%96%9C%E7%BE%8A%E7%BE%8A%E4%B8%8E%E7%81%B0%E5%A4%AA%E7%8B%BC%E7%9A%84%E5%B9%B4%E7%BB%88%E5%9B%9E%E4%BF%A1) — 833.5万
38. [美国著名演员伊斯特伍德去世](https://www.douyin.com/search/%E7%BE%8E%E5%9B%BD%E8%91%97%E5%90%8D%E6%BC%94%E5%91%98%E4%BC%8A%E6%96%AF%E7%89%B9%E4%BC%8D%E5%BE%B7%E5%8E%BB%E4%B8%96) — 825.3万
39. [孙悦喊你交年度答卷](https://www.douyin.com/search/%E5%AD%99%E6%82%A6%E5%96%8A%E4%BD%A0%E4%BA%A4%E5%B9%B4%E5%BA%A6%E7%AD%94%E5%8D%B7) — 800.8万
40. [吕德华又来帮天蚕土豆王者冲分](https://www.douyin.com/search/%E5%90%95%E5%BE%B7%E5%8D%8E%E5%8F%88%E6%9D%A5%E5%B8%AE%E5%A4%A9%E8%9A%95%E5%9C%9F%E8%B1%86%E7%8E%8B%E8%80%85%E5%86%B2%E5%88%86) — 800.5万
41. [冬天的牛羊肉火锅馋很久了](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E7%9A%84%E7%89%9B%E7%BE%8A%E8%82%89%E7%81%AB%E9%94%85%E9%A6%8B%E5%BE%88%E4%B9%85%E4%BA%86) — 798.9万
42. [刘浩存新剧为黄轩撑腰](https://www.douyin.com/search/%E5%88%98%E6%B5%A9%E5%AD%98%E6%96%B0%E5%89%A7%E4%B8%BA%E9%BB%84%E8%BD%A9%E6%92%91%E8%85%B0) — 786.5万
43. [美顺与长生过日子烟火气](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E8%BF%87%E6%97%A5%E5%AD%90%E7%83%9F%E7%81%AB%E6%B0%94) — 782.5万
44. [东契奇受伤提前退赛](https://www.douyin.com/search/%E4%B8%9C%E5%A5%91%E5%A5%87%E5%8F%97%E4%BC%A4%E6%8F%90%E5%89%8D%E9%80%80%E8%B5%9B) — 782.3万
45. [美顺与长生千禧年婚礼](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%8D%83%E7%A6%A7%E5%B9%B4%E5%A9%9A%E7%A4%BC) — 781.1万
46. [山西新绛化工厂爆炸现场航拍画面](https://www.douyin.com/search/%E5%B1%B1%E8%A5%BF%E6%96%B0%E7%BB%9B%E5%8C%96%E5%B7%A5%E5%8E%82%E7%88%86%E7%82%B8%E7%8E%B0%E5%9C%BA%E8%88%AA%E6%8B%8D%E7%94%BB%E9%9D%A2) — 779.9万
47. [长津湖战役胜利76周年](https://www.douyin.com/search/%E9%95%BF%E6%B4%A5%E6%B9%96%E6%88%98%E5%BD%B9%E8%83%9C%E5%88%A976%E5%91%A8%E5%B9%B4) — 779.9万
48. [抖王杯四强诞生](https://www.douyin.com/search/%E6%8A%96%E7%8E%8B%E6%9D%AF%E5%9B%9B%E5%BC%BA%E8%AF%9E%E7%94%9F) — 779.5万
49. [紫色大丽花今日开播](https://www.douyin.com/search/%E7%B4%AB%E8%89%B2%E5%A4%A7%E4%B8%BD%E8%8A%B1%E4%BB%8A%E6%97%A5%E5%BC%80%E6%92%AD) — 778.2万
50. [黄轩新剧送刘浩存一兜口红](https://www.douyin.com/search/%E9%BB%84%E8%BD%A9%E6%96%B0%E5%89%A7%E9%80%81%E5%88%98%E6%B5%A9%E5%AD%98%E4%B8%80%E5%85%9C%E5%8F%A3%E7%BA%A2) — 778万

### 小红书

1. [用万能旅行拍照姿势美美出片](https://www.xiaohongshu.com/search_result?keyword=%E7%94%A8%E4%B8%87%E8%83%BD%E6%97%85%E8%A1%8C%E6%8B%8D%E7%85%A7%E5%A7%BF%E5%8A%BF%E7%BE%8E%E7%BE%8E%E5%87%BA%E7%89%87) — 947.5万 · 热
2. [耗时三年拍下古诗词里的中国](https://www.xiaohongshu.com/search_result?keyword=%E8%80%97%E6%97%B6%E4%B8%89%E5%B9%B4%E6%8B%8D%E4%B8%8B%E5%8F%A4%E8%AF%97%E8%AF%8D%E9%87%8C%E7%9A%84%E4%B8%AD%E5%9B%BD) — 934.8万 · 热
3. [我拍到了海鸥雨](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E6%8B%8D%E5%88%B0%E4%BA%86%E6%B5%B7%E9%B8%A5%E9%9B%A8) — 903.2万
4. [超日常美食教程速来get](https://www.xiaohongshu.com/search_result?keyword=%E8%B6%85%E6%97%A5%E5%B8%B8%E7%BE%8E%E9%A3%9F%E6%95%99%E7%A8%8B%E9%80%9F%E6%9D%A5get) — 886万
5. [定格这一刻的日照金山](https://www.xiaohongshu.com/search_result?keyword=%E5%AE%9A%E6%A0%BC%E8%BF%99%E4%B8%80%E5%88%BB%E7%9A%84%E6%97%A5%E7%85%A7%E9%87%91%E5%B1%B1) — 871.1万
6. [你可以永远相信赛里木湖的美景](https://www.xiaohongshu.com/search_result?keyword=%E4%BD%A0%E5%8F%AF%E4%BB%A5%E6%B0%B8%E8%BF%9C%E7%9B%B8%E4%BF%A1%E8%B5%9B%E9%87%8C%E6%9C%A8%E6%B9%96%E7%9A%84%E7%BE%8E%E6%99%AF) — 783.1万 · 热
7. [拼豆上也可以作画了](https://www.xiaohongshu.com/search_result?keyword=%E6%8B%BC%E8%B1%86%E4%B8%8A%E4%B9%9F%E5%8F%AF%E4%BB%A5%E4%BD%9C%E7%94%BB%E4%BA%86) — 749.8万 · 热
8. [我的家庭旅行更像是打副本](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E7%9A%84%E5%AE%B6%E5%BA%AD%E6%97%85%E8%A1%8C%E6%9B%B4%E5%83%8F%E6%98%AF%E6%89%93%E5%89%AF%E6%9C%AC) — 737.1万
9. [原来古诗词里的河南真的存在](https://www.xiaohongshu.com/search_result?keyword=%E5%8E%9F%E6%9D%A5%E5%8F%A4%E8%AF%97%E8%AF%8D%E9%87%8C%E7%9A%84%E6%B2%B3%E5%8D%97%E7%9C%9F%E7%9A%84%E5%AD%98%E5%9C%A8) — 727.8万 · 热
10. [蒸出了奶香爆米花馒头](https://www.xiaohongshu.com/search_result?keyword=%E8%92%B8%E5%87%BA%E4%BA%86%E5%A5%B6%E9%A6%99%E7%88%86%E7%B1%B3%E8%8A%B1%E9%A6%92%E5%A4%B4) — 716.2万 · 热
11. [这可能是江西最被低估的一座山](https://www.xiaohongshu.com/search_result?keyword=%E8%BF%99%E5%8F%AF%E8%83%BD%E6%98%AF%E6%B1%9F%E8%A5%BF%E6%9C%80%E8%A2%AB%E4%BD%8E%E4%BC%B0%E7%9A%84%E4%B8%80%E5%BA%A7%E5%B1%B1) — 703万
12. [海边日落赴一场温柔约会](https://www.xiaohongshu.com/search_result?keyword=%E6%B5%B7%E8%BE%B9%E6%97%A5%E8%90%BD%E8%B5%B4%E4%B8%80%E5%9C%BA%E6%B8%A9%E6%9F%94%E7%BA%A6%E4%BC%9A) — 689.4万 · 热
13. [拼豆也能当火漆印章玩](https://www.xiaohongshu.com/search_result?keyword=%E6%8B%BC%E8%B1%86%E4%B9%9F%E8%83%BD%E5%BD%93%E7%81%AB%E6%BC%86%E5%8D%B0%E7%AB%A0%E7%8E%A9) — 241.7万
14. [我创造了新型遛狗法](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E5%88%9B%E9%80%A0%E4%BA%86%E6%96%B0%E5%9E%8B%E9%81%9B%E7%8B%97%E6%B3%95) — 231.8万 · 热
15. [用镜头捕捉四季如画](https://www.xiaohongshu.com/search_result?keyword=%E7%94%A8%E9%95%9C%E5%A4%B4%E6%8D%95%E6%8D%89%E5%9B%9B%E5%AD%A3%E5%A6%82%E7%94%BB) — 222.8万 · 热
16. [笔墨重现课本诗意](https://www.xiaohongshu.com/search_result?keyword=%E7%AC%94%E5%A2%A8%E9%87%8D%E7%8E%B0%E8%AF%BE%E6%9C%AC%E8%AF%97%E6%84%8F) — 213.5万
17. [拍到了洱海的丁达尔效应](https://www.xiaohongshu.com/search_result?keyword=%E6%8B%8D%E5%88%B0%E4%BA%86%E6%B4%B1%E6%B5%B7%E7%9A%84%E4%B8%81%E8%BE%BE%E5%B0%94%E6%95%88%E5%BA%94) — 203.3万 · 热
18. [珠圆玉润妆完全是淡颜天菜](https://www.xiaohongshu.com/search_result?keyword=%E7%8F%A0%E5%9C%86%E7%8E%89%E6%B6%A6%E5%A6%86%E5%AE%8C%E5%85%A8%E6%98%AF%E6%B7%A1%E9%A2%9C%E5%A4%A9%E8%8F%9C) — 193.8万 · 热
19. [碎钻美甲指尖藏着细碎星光](https://www.xiaohongshu.com/search_result?keyword=%E7%A2%8E%E9%92%BB%E7%BE%8E%E7%94%B2%E6%8C%87%E5%B0%96%E8%97%8F%E7%9D%80%E7%BB%86%E7%A2%8E%E6%98%9F%E5%85%89) — 184.5万
20. [我来当旅行中的颜色猎手](https://www.xiaohongshu.com/search_result?keyword=%E6%88%91%E6%9D%A5%E5%BD%93%E6%97%85%E8%A1%8C%E4%B8%AD%E7%9A%84%E9%A2%9C%E8%89%B2%E7%8C%8E%E6%89%8B) — 175.7万 · 热

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-24.md)
<!-- END HOTSEARCH -->

## 特性

- **三个平台，一种结构**：微博、抖音、小红书统一为 `rank / title / url / hot / tag`，平台特有字段放进 `extra`。
- **实时与归档分离**：高频运行只发布 Pages 的 `latest.json`，不写 git；每小时才落一份归档（最新归档快照为 `data/latest-hourly.json`），避免仓库历史膨胀。
- **过滤广告**：微博接口里混在 `realtime` 中的推广位（`is_ad=1`）会被剔除，不占榜单名次。
- **限流友好**：识别小红书 `300013` 限流码，不连续重试；普通失败按 2s → 4s → 8s 指数退避。
- **零数据库依赖**：默认写文件，可直接用 GitHub Pages、对象存储或任意静态服务消费。
- **可持续归档**：小时快照 + 按天重建的 `summary.json` + 每日 Markdown 归档，重复运行或补抓都不会污染统计。
- **常驻模式**：`daemon` 子命令按间隔运行，连续失败时自动退避到 15 分钟。

## 快速开始

需要 Go 1.27+。

```bash
git clone https://github.com/solarhell/hot-search-crawler.git
cd hot-search-crawler

# 抓取一次，并更新 README 里的今日热榜
go run ./cmd/hot-search-crawler crawl --update-readme

# 只看看当前数据，不落盘
go run ./cmd/hot-search-crawler crawl --dry-run

# 只生成实时 JSON（用于 Pages 发布，不写小时快照/日报）
go run ./cmd/hot-search-crawler crawl --live --data dist
```

也可以直接安装：

```bash
go install github.com/solarhell/hot-search-crawler/cmd/hot-search-crawler@latest
```

构建二进制：

```bash
go build -o bin/hot-search-crawler ./cmd/hot-search-crawler
./bin/hot-search-crawler crawl
```

## 输出结构

```text
data/
  2026-10-30/
    09.json          # 每小时一次完整抓取（含各平台成功/失败状态）
    10.json
    summary.json     # 当天聚合：最高热度、最好名次、在榜次数、首次/最后出现
  latest-hourly.json # 最近一次小时归档快照；实时数据见 GitHub Pages
archives/
  2026-10-30.md      # 当天热榜 Markdown 归档
README.md            # 标记区间内的今日热榜
```

小时快照：

```json
{
  "schema_version": 1,
  "generated_at": "2026-10-30T09:32:05+08:00",
  "timezone": "Asia/Shanghai",
  "boards": [
    {
      "platform": "weibo",
      "name": "微博",
      "ok": true,
      "fetched_at": "2026-10-30T09:32:05+08:00",
      "elapsed_ms": 126,
      "items": [
        {
          "rank": 1,
          "title": "TES战胜BLG",
          "url": "https://s.weibo.com/weibo?q=TES%E6%88%98%E8%83%9CBLG",
          "hot": 1748429,
          "tag": "新"
        }
      ]
    }
  ]
}
```

抓取失败的平台也会保留在快照里，`ok` 为 `false`，`error` 写原因，`items` 为空数组。单个平台失败不会影响其他平台。

小红书等平台的热度是 `"947.5w"` 这样的文本，`hot` 会归一化成 `9475000`，同时用 `hot_text` 保留原始值。

## 平台说明

| 平台 | 接口 | 热度字段 | 备注 |
| --- | --- | --- | --- |
| 微博 | `weibo.com/ajax/side/hotSearch` | `num` | 使用 Chrome TLS 指纹；过滤 `is_ad=1` |
| 抖音 | `aweme.snssdk.com/aweme/v1/hot/search/list/` | `hot_value` | 只取 `word_list`，不混入“实时上升热点” |
| 小红书 | `edith.xiaohongshu.com/api/sns/v1/search/hot_list` | `score`（`947.5w`） | 复用固定 iOS 设备指纹，可能被限流 |

小红书没有公开热榜接口，`internal/source/xiaohongshu.go` 中的请求头来自客户端抓包。同一设备指纹被间歇性拒绝（`300013`）是常态，程序会按限流处理并保留其他平台的数据。指纹可能随客户端升级失效，届时需要重新抓包，或用 `--sources weibo,douyin` 暂时关闭小红书。

## 命令行

```text
hot-search-crawler crawl [flags]     抓取一次
hot-search-crawler daemon [flags]    常驻定时抓取
hot-search-crawler sources           列出内置平台
hot-search-crawler version           显示版本
```

常用参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--sources` | `weibo,douyin,xiaohongshu` | 启用的平台，逗号分隔 |
| `--top` | `20` | 每个平台保留的条数 |
| `--data` | `data` | 小时快照目录 |
| `--archives` | `archives` | 每日 Markdown 归档目录 |
| `--readme` | `README.md` | README 路径 |
| `--update-readme` | `false` | 把今日热榜写入 README |
| `--live` | `false` | 只写实时 `latest.json`，不生成小时快照/日报/README |
| `--dry-run` | `false` | 只输出快照 JSON，不写文件 |
| `--timeout` | `25s` | 单次请求超时 |
| `--retries` | `2` | 普通失败的重试次数（限流不重试） |
| `--interval` | `30m` | 仅 `daemon`：抓取间隔 |
| `--debug` | `false` | 输出调试日志 |

`crawl` 在至少一个平台成功时返回 0；全部失败返回 1，但失败快照仍会写入，便于排查。`daemon` 不会因单轮失败退出。

## 更新频率与调度

| 数据 | 频率 | 发布位置 | 触发方式 |
| --- | --- | --- | --- |
| 实时快照 | 每 10 分钟 | GitHub Pages `latest.json` | Cloudflare Worker → `live.yml`；GitHub `schedule` `:13/:43` 兜底 |
| 小时归档 | 每小时 | `data/`、`archives/`、README | Cloudflare Worker `:23` + GitHub `schedule` `:47` 兜底 |

GitHub Actions 自带的 `schedule` 是 best-effort：2026 年实测常见延迟 1.5–4.5 小时，低活跃仓库的每小时任务实际每天只跑 4–8 次，丢跑不会留下记录。因此实时链路改为 Cloudflare Worker 调用 `workflow_dispatch`，部署步骤见 **[Cloudflare Worker 文档](deploy/cloudflare-worker/README.md)**；cron-job.org 和 systemd timer 的替代方案见 [外部定时器文档](docs/external-scheduler.md)。

高频运行只发布 Pages，不写 git，原因是单次快照约 24KB，10 分钟一次会让仓库一年增长数百 MB；归档仍保持每小时一份，兼顾历史价值和仓库体积。

## GitHub Actions

仓库内置三个工作流：

- [`live.yml`](.github/workflows/live.yml)：由 Cloudflare Worker 每 10 分钟触发，抓取后只把 `latest.json` 部署到 GitHub Pages，不产生 git 提交；GitHub `schedule` 在 `:13/:43` 做低频兜底。
- [`crawl.yml`](.github/workflows/crawl.yml)：每小时归档，写入小时快照、日报和 README。Cloudflare Worker 在 `:23` 触发，GitHub 自带 `schedule` 在 `:47` 兜底；如果当前小时已有快照则自动跳过，避免重复提交。
- [`test.yml`](.github/workflows/test.yml)：只在代码变更时运行 `go vet` 和 `go test -race`，数据提交不会触发。

第一次使用需要：

1. 在 **Settings → Actions → General** 确认 Workflow permissions 为 **Read and write permissions**。
2. 在 **Settings → Pages** 把 Source 设为 **GitHub Actions**（或运行一次 `live.yml`，按提示授权）。
3. 按 [Cloudflare Worker 部署文档](deploy/cloudflare-worker/README.md) 创建 fine-grained PAT 并部署 Worker；也支持 cron-job.org 或自己的 systemd timer，见 [外部定时器文档](docs/external-scheduler.md)。

### 部署 Cloudflare Worker

```bash
cd deploy/cloudflare-worker
npm install
npx wrangler login
npx wrangler secret put GITHUB_TOKEN
npm run deploy
```

Worker 的两个 cron 会分别触发 `live.yml`（每 10 分钟）和 `crawl.yml`（每小时 :23）。完整说明和失败告警配置见 [deploy/cloudflare-worker/README.md](deploy/cloudflare-worker/README.md)。

如果 GitHub Runner 访问国内接口不稳定，可以在 workflow 中给抓取步骤设置 `HTTPS_PROXY`，surf 会读取标准代理环境变量：

```yaml
- name: Crawl
  env:
    HTTPS_PROXY: ${{ secrets.HTTPS_PROXY }}
  run: go run ./cmd/hot-search-crawler crawl --update-readme
```

## 新增平台

实现 `internal/source.Source`：

```go
type Source interface {
    ID() string
    Name() string
    Fetch(ctx context.Context, limit int) ([]Item, error)
}
```

然后在 `internal/source/registry.go` 的 `All()` 里注册。解析逻辑建议拆成纯函数并用 `testdata/` 中的真实报文做单元测试，HTTP 请求、超时、重试和落盘由框架统一处理。

## 设计取舍

- **每次从小时文件重建日报**：`summary.json` 不是增量合并，而是读取当天所有 `HH.json` 重新聚合。这样重复运行、手动补抓、删除异常快照都不会让统计漂移。
- **广告与空标题在计数前过滤**：`--top` 限制的是有效条目数，不会被推广位占掉名额。
- **限流不重试**：小红书 `300013` 的 `RetryAfter` 是 10 分钟，连续敲门只会延长封禁；普通网络错误才走指数退避。
- **固定北京时间**：文件名和日报统一用 UTC+8，避免服务器时区不同导致目录漂移。

## 免责声明

本项目仅用于学习和技术研究。热搜数据归各平台所有，请遵守目标网站的 robots.txt、服务条款和当地法律法规；不要高频请求、绕过付费能力或用于商业用途。因使用本项目产生的任何后果由使用者自行承担。

## License

[MIT](LICENSE)
