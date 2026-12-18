# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-19 06:33**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [QQ音乐2026年度单曲播放量TOP50](https://s.weibo.com/weibo?q=%23QQ%E9%9F%B3%E4%B9%902026%E5%B9%B4%E5%BA%A6%E5%8D%95%E6%9B%B2%E6%92%AD%E6%94%BE%E9%87%8FTOP50%23) — 57.8万 · 热
2. [男子订婚后因是试管婴儿被退婚](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E8%AE%A2%E5%A9%9A%E5%90%8E%E5%9B%A0%E6%98%AF%E8%AF%95%E7%AE%A1%E5%A9%B4%E5%84%BF%E8%A2%AB%E9%80%80%E5%A9%9A%23) — 32.6万 · 热
3. [在外裤里穿宽松的裤子才会暖和](https://s.weibo.com/weibo?q=%E5%9C%A8%E5%A4%96%E8%A3%A4%E9%87%8C%E7%A9%BF%E5%AE%BD%E6%9D%BE%E7%9A%84%E8%A3%A4%E5%AD%90%E6%89%8D%E4%BC%9A%E6%9A%96%E5%92%8C) — 32.2万
4. [2027年三农工作怎么干](https://s.weibo.com/weibo?q=%232027%E5%B9%B4%E4%B8%89%E5%86%9C%E5%B7%A5%E4%BD%9C%E6%80%8E%E4%B9%88%E5%B9%B2%23) — 25万
5. [suk 青稚白小纯](https://s.weibo.com/weibo?q=suk+%E9%9D%92%E7%A8%9A%E7%99%BD%E5%B0%8F%E7%BA%AF) — 21.3万
6. [虞书欣神之十秒](https://s.weibo.com/weibo?q=%23%E8%99%9E%E4%B9%A6%E6%AC%A3%E7%A5%9E%E4%B9%8B%E5%8D%81%E7%A7%92%23) — 17万 · 新
7. [曝短剧演员赵早儿死因](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E7%9F%AD%E5%89%A7%E6%BC%94%E5%91%98%E8%B5%B5%E6%97%A9%E5%84%BF%E6%AD%BB%E5%9B%A0%23) — 16.7万 · 热
8. [大多数985高校已本研倒挂](https://s.weibo.com/weibo?q=%23%E5%A4%A7%E5%A4%9A%E6%95%B0985%E9%AB%98%E6%A0%A1%E5%B7%B2%E6%9C%AC%E7%A0%94%E5%80%92%E6%8C%82%23) — 13.6万
9. [日本北海道7.2级地震](https://s.weibo.com/weibo?q=%23%E6%97%A5%E6%9C%AC%E5%8C%97%E6%B5%B7%E9%81%937.2%E7%BA%A7%E5%9C%B0%E9%9C%87%23) — 13.6万
10. [章莹颖遇害近10年连头发都找不到](https://s.weibo.com/weibo?q=%23%E7%AB%A0%E8%8E%B9%E9%A2%96%E9%81%87%E5%AE%B3%E8%BF%9110%E5%B9%B4%E8%BF%9E%E5%A4%B4%E5%8F%91%E9%83%BD%E6%89%BE%E4%B8%8D%E5%88%B0%23) — 13.6万 · 热
11. [TFBOYS 私下聚会](https://s.weibo.com/weibo?q=TFBOYS+%E7%A7%81%E4%B8%8B%E8%81%9A%E4%BC%9A) — 13.6万 · 热
12. [黄子韬徐艺洋儿子长这么高了](https://s.weibo.com/weibo?q=%23%E9%BB%84%E5%AD%90%E9%9F%AC%E5%BE%90%E8%89%BA%E6%B4%8B%E5%84%BF%E5%AD%90%E9%95%BF%E8%BF%99%E4%B9%88%E9%AB%98%E4%BA%86%23) — 13.6万 · 热
13. [何猷君甲亢哥因C罗相互攀比](https://s.weibo.com/weibo?q=%23%E4%BD%95%E7%8C%B7%E5%90%9B%E7%94%B2%E4%BA%A2%E5%93%A5%E5%9B%A0C%E7%BD%97%E7%9B%B8%E4%BA%92%E6%94%80%E6%AF%94%23) — 13.6万
14. [孔刘宋慧乔新剧半裸镜头](https://s.weibo.com/weibo?q=%23%E5%AD%94%E5%88%98%E5%AE%8B%E6%85%A7%E4%B9%94%E6%96%B0%E5%89%A7%E5%8D%8A%E8%A3%B8%E9%95%9C%E5%A4%B4%23) — 13.6万 · 热
15. [suk说训练像坐牢](https://s.weibo.com/weibo?q=suk%E8%AF%B4%E8%AE%AD%E7%BB%83%E5%83%8F%E5%9D%90%E7%89%A2) — 13.4万
16. [梁杰财葬礼](https://s.weibo.com/weibo?q=%23%E6%A2%81%E6%9D%B0%E8%B4%A2%E8%91%AC%E7%A4%BC%23) — 13.2万
17. [高迪公关晒与大美聊天记录](https://s.weibo.com/weibo?q=%23%E9%AB%98%E8%BF%AA%E5%85%AC%E5%85%B3%E6%99%92%E4%B8%8E%E5%A4%A7%E7%BE%8E%E8%81%8A%E5%A4%A9%E8%AE%B0%E5%BD%95%23) — 12.5万 · 新
18. [青稚听到白小纯留给青稚的反应](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E5%90%AC%E5%88%B0%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%95%99%E7%BB%99%E9%9D%92%E7%A8%9A%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 11万
19. [大美怒斥高迪骂她妈](https://s.weibo.com/weibo?q=%23%E5%A4%A7%E7%BE%8E%E6%80%92%E6%96%A5%E9%AB%98%E8%BF%AA%E9%AA%82%E5%A5%B9%E5%A6%88%23) — 11万
20. [5年初恋死在30分钟视频里](https://s.weibo.com/weibo?q=5%E5%B9%B4%E5%88%9D%E6%81%8B%E6%AD%BB%E5%9C%A830%E5%88%86%E9%92%9F%E8%A7%86%E9%A2%91%E9%87%8C) — 10.8万
21. [孔刘宋慧乔床戏](https://s.weibo.com/weibo?q=%23%E5%AD%94%E5%88%98%E5%AE%8B%E6%85%A7%E4%B9%94%E5%BA%8A%E6%88%8F%23) — 10.8万 · 热
22. [贷款70万买迈巴赫跑网约车](https://s.weibo.com/weibo?q=%E8%B4%B7%E6%AC%BE70%E4%B8%87%E4%B9%B0%E8%BF%88%E5%B7%B4%E8%B5%AB%E8%B7%91%E7%BD%91%E7%BA%A6%E8%BD%A6) — 10.6万
23. [周震南真男人](https://s.weibo.com/weibo?q=%E5%91%A8%E9%9C%87%E5%8D%97%E7%9C%9F%E7%94%B7%E4%BA%BA) — 10.4万 · 新
24. [网贷坦白金额只有实际十分之一](https://s.weibo.com/weibo?q=%E7%BD%91%E8%B4%B7%E5%9D%A6%E7%99%BD%E9%87%91%E9%A2%9D%E5%8F%AA%E6%9C%89%E5%AE%9E%E9%99%85%E5%8D%81%E5%88%86%E4%B9%8B%E4%B8%80) — 10.2万
25. [917吨猪肉跨三省无人拦](https://s.weibo.com/weibo?q=917%E5%90%A8%E7%8C%AA%E8%82%89%E8%B7%A8%E4%B8%89%E7%9C%81%E6%97%A0%E4%BA%BA%E6%8B%A6) — 10.1万
26. [俄士兵临终说我爱你妻子吼怎么拿钱](https://s.weibo.com/weibo?q=%E4%BF%84%E5%A3%AB%E5%85%B5%E4%B8%B4%E7%BB%88%E8%AF%B4%E6%88%91%E7%88%B1%E4%BD%A0%E5%A6%BB%E5%AD%90%E5%90%BC%E6%80%8E%E4%B9%88%E6%8B%BF%E9%92%B1) — 9.2万
27. [2027年KPL春季赛](https://s.weibo.com/weibo?q=%232027%E5%B9%B4KPL%E6%98%A5%E5%AD%A3%E8%B5%9B%23) — 9.1万
28. [外交部连发4个严重](https://s.weibo.com/weibo?q=%23%E5%A4%96%E4%BA%A4%E9%83%A8%E8%BF%9E%E5%8F%914%E4%B8%AA%E4%B8%A5%E9%87%8D%23) — 8.8万 · 热
29. [朱铭骏家属发布讣告](https://s.weibo.com/weibo?q=%23%E6%9C%B1%E9%93%AD%E9%AA%8F%E5%AE%B6%E5%B1%9E%E5%8F%91%E5%B8%83%E8%AE%A3%E5%91%8A%23) — 8.7万
30. [日军挖走南京大屠杀泥土建造观音](https://s.weibo.com/weibo?q=%23%E6%97%A5%E5%86%9B%E6%8C%96%E8%B5%B0%E5%8D%97%E4%BA%AC%E5%A4%A7%E5%B1%A0%E6%9D%80%E6%B3%A5%E5%9C%9F%E5%BB%BA%E9%80%A0%E8%A7%82%E9%9F%B3%23) — 8.7万
31. [看易立竞采访电竞小子那段了吗](https://s.weibo.com/weibo?q=%23%E7%9C%8B%E6%98%93%E7%AB%8B%E7%AB%9E%E9%87%87%E8%AE%BF%E7%94%B5%E7%AB%9E%E5%B0%8F%E5%AD%90%E9%82%A3%E6%AE%B5%E4%BA%86%E5%90%97%23) — 8.7万 · 新
32. [张天阳晒虞书欣演唱会plog](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E5%A4%A9%E9%98%B3%E6%99%92%E8%99%9E%E4%B9%A6%E6%AC%A3%E6%BC%94%E5%94%B1%E4%BC%9Aplog%23) — 8.7万 · 新
33. [朱志鑫是有多贵](https://s.weibo.com/weibo?q=%23%E6%9C%B1%E5%BF%97%E9%91%AB%E6%98%AF%E6%9C%89%E5%A4%9A%E8%B4%B5%23) — 8.7万 · 新
34. [甲亢哥问何猷君是不是亿万富翁](https://s.weibo.com/weibo?q=%23%E7%94%B2%E4%BA%A2%E5%93%A5%E9%97%AE%E4%BD%95%E7%8C%B7%E5%90%9B%E6%98%AF%E4%B8%8D%E6%98%AF%E4%BA%BF%E4%B8%87%E5%AF%8C%E7%BF%81%23) — 8.7万
35. [高迪公关骂大美](https://s.weibo.com/weibo?q=%23%E9%AB%98%E8%BF%AA%E5%85%AC%E5%85%B3%E9%AA%82%E5%A4%A7%E7%BE%8E%23) — 8.4万
36. [时代峰峻工作人员关直播速度](https://s.weibo.com/weibo?q=%23%E6%97%B6%E4%BB%A3%E5%B3%B0%E5%B3%BB%E5%B7%A5%E4%BD%9C%E4%BA%BA%E5%91%98%E5%85%B3%E7%9B%B4%E6%92%AD%E9%80%9F%E5%BA%A6%23) — 7.9万 · 新
37. [神森森 4AM](https://s.weibo.com/weibo?q=%E7%A5%9E%E6%A3%AE%E6%A3%AE+4AM) — 7.7万
38. [侯明昊花少6正常人](https://s.weibo.com/weibo?q=%23%E4%BE%AF%E6%98%8E%E6%98%8A%E8%8A%B1%E5%B0%916%E6%AD%A3%E5%B8%B8%E4%BA%BA%23) — 7.3万 · 综艺
39. [买车的底层逻辑不一样了](https://s.weibo.com/weibo?q=%E4%B9%B0%E8%BD%A6%E7%9A%84%E5%BA%95%E5%B1%82%E9%80%BB%E8%BE%91%E4%B8%8D%E4%B8%80%E6%A0%B7%E4%BA%86) — 7.3万
40. [井柏然背后拥抱迟蓬引争议](https://s.weibo.com/weibo?q=%23%E4%BA%95%E6%9F%8F%E7%84%B6%E8%83%8C%E5%90%8E%E6%8B%A5%E6%8A%B1%E8%BF%9F%E8%93%AC%E5%BC%95%E4%BA%89%E8%AE%AE%23) — 6.9万
41. [章莹颖父亲想到女儿还在垃圾场就愧疚](https://s.weibo.com/weibo?q=%23%E7%AB%A0%E8%8E%B9%E9%A2%96%E7%88%B6%E4%BA%B2%E6%83%B3%E5%88%B0%E5%A5%B3%E5%84%BF%E8%BF%98%E5%9C%A8%E5%9E%83%E5%9C%BE%E5%9C%BA%E5%B0%B1%E6%84%A7%E7%96%9A%23) — 6.5万
42. [日本北海道7.2级地震现场画面](https://s.weibo.com/weibo?q=%23%E6%97%A5%E6%9C%AC%E5%8C%97%E6%B5%B7%E9%81%937.2%E7%BA%A7%E5%9C%B0%E9%9C%87%E7%8E%B0%E5%9C%BA%E7%94%BB%E9%9D%A2%23) — 6.3万
43. [花少北回应被指回来圈钱](https://s.weibo.com/weibo?q=%23%E8%8A%B1%E5%B0%91%E5%8C%97%E5%9B%9E%E5%BA%94%E8%A2%AB%E6%8C%87%E5%9B%9E%E6%9D%A5%E5%9C%88%E9%92%B1%23) — 6.2万 · 新
44. [白鹿不去星光大赏的原因](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E4%B8%8D%E5%8E%BB%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E7%9A%84%E5%8E%9F%E5%9B%A0%23) — 6.2万 · 盛典
45. [无痕状态](https://s.weibo.com/weibo?q=%23%E6%97%A0%E7%97%95%E7%8A%B6%E6%80%81%23) — 6万
46. [考研时间](https://s.weibo.com/weibo?q=%E8%80%83%E7%A0%94%E6%97%B6%E9%97%B4) — 5.7万
47. [李川 白云苍](https://s.weibo.com/weibo?q=%E6%9D%8E%E5%B7%9D+%E7%99%BD%E4%BA%91%E8%8B%8D) — 5.7万
48. [野桃道歉](https://s.weibo.com/weibo?q=%E9%87%8E%E6%A1%83%E9%81%93%E6%AD%89) — 5.3万
49. [刘宇宁回丹东哭了](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%AE%87%E5%AE%81%E5%9B%9E%E4%B8%B9%E4%B8%9C%E5%93%AD%E4%BA%86%23) — 5.1万 · 综艺
50. [杨洋羊年春晚](https://s.weibo.com/weibo?q=%E6%9D%A8%E6%B4%8B%E7%BE%8A%E5%B9%B4%E6%98%A5%E6%99%9A) — 5万 · 晚会

### 抖音

1. [冬天的鲜香麻辣都在锅里](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E7%9A%84%E9%B2%9C%E9%A6%99%E9%BA%BB%E8%BE%A3%E9%83%BD%E5%9C%A8%E9%94%85%E9%87%8C) — 1210.1万
2. [和平精英单挑王对决来了](https://www.douyin.com/search/%E5%92%8C%E5%B9%B3%E7%B2%BE%E8%8B%B1%E5%8D%95%E6%8C%91%E7%8E%8B%E5%AF%B9%E5%86%B3%E6%9D%A5%E4%BA%86) — 1209.5万
3. [吴宜泽锁定年终世界第一](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD%E9%94%81%E5%AE%9A%E5%B9%B4%E7%BB%88%E4%B8%96%E7%95%8C%E7%AC%AC%E4%B8%80) — 1202.7万
4. [日本政府正式确定新版安保三文件](https://www.douyin.com/search/%E6%97%A5%E6%9C%AC%E6%94%BF%E5%BA%9C%E6%AD%A3%E5%BC%8F%E7%A1%AE%E5%AE%9A%E6%96%B0%E7%89%88%E5%AE%89%E4%BF%9D%E4%B8%89%E6%96%87%E4%BB%B6) — 1184.6万
5. [数说2026全国粮食增产](https://www.douyin.com/search/%E6%95%B0%E8%AF%B42026%E5%85%A8%E5%9B%BD%E7%B2%AE%E9%A3%9F%E5%A2%9E%E4%BA%A7) — 1177.6万
6. [千岛群岛发生7.0级地震](https://www.douyin.com/search/%E5%8D%83%E5%B2%9B%E7%BE%A4%E5%B2%9B%E5%8F%91%E7%94%9F7.0%E7%BA%A7%E5%9C%B0%E9%9C%87) — 1151.3万
7. [智神星一号完成垂直起降技术验证](https://www.douyin.com/search/%E6%99%BA%E7%A5%9E%E6%98%9F%E4%B8%80%E5%8F%B7%E5%AE%8C%E6%88%90%E5%9E%82%E7%9B%B4%E8%B5%B7%E9%99%8D%E6%8A%80%E6%9C%AF%E9%AA%8C%E8%AF%81) — 1139.9万
8. [羽球人的神图单发](https://www.douyin.com/search/%E7%BE%BD%E7%90%83%E4%BA%BA%E7%9A%84%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91) — 1054.9万
9. [恩德里克公开表态希望离开皇马](https://www.douyin.com/search/%E6%81%A9%E5%BE%B7%E9%87%8C%E5%85%8B%E5%85%AC%E5%BC%80%E8%A1%A8%E6%80%81%E5%B8%8C%E6%9C%9B%E7%A6%BB%E5%BC%80%E7%9A%87%E9%A9%AC) — 1053万
10. [雪中悍刀行首播观后感](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E9%A6%96%E6%92%AD%E8%A7%82%E5%90%8E%E6%84%9F) — 934.8万
11. [大主宰3神二代小队集结](https://www.douyin.com/search/%E5%A4%A7%E4%B8%BB%E5%AE%B03%E7%A5%9E%E4%BA%8C%E4%BB%A3%E5%B0%8F%E9%98%9F%E9%9B%86%E7%BB%93) — 928.8万
12. [罗素兄弟透露复联6三周后开拍](https://www.douyin.com/search/%E7%BD%97%E7%B4%A0%E5%85%84%E5%BC%9F%E9%80%8F%E9%9C%B2%E5%A4%8D%E8%81%946%E4%B8%89%E5%91%A8%E5%90%8E%E5%BC%80%E6%8B%8D) — 928万
13. [C罗回应父子同场竞技可能性](https://www.douyin.com/search/C%E7%BD%97%E5%9B%9E%E5%BA%94%E7%88%B6%E5%AD%90%E5%90%8C%E5%9C%BA%E7%AB%9E%E6%8A%80%E5%8F%AF%E8%83%BD%E6%80%A7) — 926.1万
14. [克里米亚大桥再次遭袭](https://www.douyin.com/search/%E5%85%8B%E9%87%8C%E7%B1%B3%E4%BA%9A%E5%A4%A7%E6%A1%A5%E5%86%8D%E6%AC%A1%E9%81%AD%E8%A2%AD) — 924.2万
15. [涉喀什马鞍山两条文旅信息不实](https://www.douyin.com/search/%E6%B6%89%E5%96%80%E4%BB%80%E9%A9%AC%E9%9E%8D%E5%B1%B1%E4%B8%A4%E6%9D%A1%E6%96%87%E6%97%85%E4%BF%A1%E6%81%AF%E4%B8%8D%E5%AE%9E) — 918万
16. [第五人格春节前瞻](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E6%98%A5%E8%8A%82%E5%89%8D%E7%9E%BB) — 902.9万
17. [有缘无份这结局我认](https://www.douyin.com/search/%E6%9C%89%E7%BC%98%E6%97%A0%E4%BB%BD%E8%BF%99%E7%BB%93%E5%B1%80%E6%88%91%E8%AE%A4) — 901.5万
18. [单依纯北京演唱会](https://www.douyin.com/search/%E5%8D%95%E4%BE%9D%E7%BA%AF%E5%8C%97%E4%BA%AC%E6%BC%94%E5%94%B1%E4%BC%9A) — 895.8万
19. [周杰伦三亚演唱会](https://www.douyin.com/search/%E5%91%A8%E6%9D%B0%E4%BC%A6%E4%B8%89%E4%BA%9A%E6%BC%94%E5%94%B1%E4%BC%9A) — 877.5万
20. [樊振东乒乓欧冠首战](https://www.douyin.com/search/%E6%A8%8A%E6%8C%AF%E4%B8%9C%E4%B9%92%E4%B9%93%E6%AC%A7%E5%86%A0%E9%A6%96%E6%88%98) — 874.1万
21. [我的脑袋住着一座游乐园](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E8%84%91%E8%A2%8B%E4%BD%8F%E7%9D%80%E4%B8%80%E5%BA%A7%E6%B8%B8%E4%B9%90%E5%9B%AD) — 848.1万
22. [就此发动虚式茈吧](https://www.douyin.com/search/%E5%B0%B1%E6%AD%A4%E5%8F%91%E5%8A%A8%E8%99%9A%E5%BC%8F%E8%8C%88%E5%90%A7) — 836.1万
23. [恭喜老己拿到大奖状了](https://www.douyin.com/search/%E6%81%AD%E5%96%9C%E8%80%81%E5%B7%B1%E6%8B%BF%E5%88%B0%E5%A4%A7%E5%A5%96%E7%8A%B6%E4%BA%86) — 831.6万
24. [火旺开启正德寺地狱副本](https://www.douyin.com/search/%E7%81%AB%E6%97%BA%E5%BC%80%E5%90%AF%E6%AD%A3%E5%BE%B7%E5%AF%BA%E5%9C%B0%E7%8B%B1%E5%89%AF%E6%9C%AC) — 816.1万
25. [养宠人看白云苍后劲好大](https://www.douyin.com/search/%E5%85%BB%E5%AE%A0%E4%BA%BA%E7%9C%8B%E7%99%BD%E4%BA%91%E8%8B%8D%E5%90%8E%E5%8A%B2%E5%A5%BD%E5%A4%A7) — 816.1万
26. [阿如那新剧喊出老实人的委屈](https://www.douyin.com/search/%E9%98%BF%E5%A6%82%E9%82%A3%E6%96%B0%E5%89%A7%E5%96%8A%E5%87%BA%E8%80%81%E5%AE%9E%E4%BA%BA%E7%9A%84%E5%A7%94%E5%B1%88) — 791.2万
27. [跨年我最想见的人](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E6%88%91%E6%9C%80%E6%83%B3%E8%A7%81%E7%9A%84%E4%BA%BA) — 789万
28. [复联5蚁人给女儿打电话看哭了](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E8%9A%81%E4%BA%BA%E7%BB%99%E5%A5%B3%E5%84%BF%E6%89%93%E7%94%B5%E8%AF%9D%E7%9C%8B%E5%93%AD%E4%BA%86) — 784.7万
29. [晒出葡萄成熟时](https://www.douyin.com/search/%E6%99%92%E5%87%BA%E8%91%A1%E8%90%84%E6%88%90%E7%86%9F%E6%97%B6) — 777.9万
30. [一口气看完第五人格新时装爆料](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E7%9C%8B%E5%AE%8C%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E6%96%B0%E6%97%B6%E8%A3%85%E7%88%86%E6%96%99) — 777.7万
31. [心诉开播](https://www.douyin.com/search/%E5%BF%83%E8%AF%89%E5%BC%80%E6%92%AD) — 777.6万
32. [挑战把自己p入复联5不被发现](https://www.douyin.com/search/%E6%8C%91%E6%88%98%E6%8A%8A%E8%87%AA%E5%B7%B1p%E5%85%A5%E5%A4%8D%E8%81%945%E4%B8%8D%E8%A2%AB%E5%8F%91%E7%8E%B0) — 777.5万
33. [刘德华24天连开20场演唱会](https://www.douyin.com/search/%E5%88%98%E5%BE%B7%E5%8D%8E24%E5%A4%A9%E8%BF%9E%E5%BC%8020%E5%9C%BA%E6%BC%94%E5%94%B1%E4%BC%9A) — 776.8万
34. [复联5观影前补课攻略](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E8%A7%82%E5%BD%B1%E5%89%8D%E8%A1%A5%E8%AF%BE%E6%94%BB%E7%95%A5) — 776万
35. [小朋友自己的事情要自己做](https://www.douyin.com/search/%E5%B0%8F%E6%9C%8B%E5%8F%8B%E8%87%AA%E5%B7%B1%E7%9A%84%E4%BA%8B%E6%83%85%E8%A6%81%E8%87%AA%E5%B7%B1%E5%81%9A) — 775.8万
36. [A2O三团年末舞台](https://www.douyin.com/search/A2O%E4%B8%89%E5%9B%A2%E5%B9%B4%E6%9C%AB%E8%88%9E%E5%8F%B0) — 775.5万
37. [第五人格COA10狱城狂欢](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BCCOA10%E7%8B%B1%E5%9F%8E%E7%8B%82%E6%AC%A2) — 774.9万
38. [这麻将一打一个不吱声](https://www.douyin.com/search/%E8%BF%99%E9%BA%BB%E5%B0%86%E4%B8%80%E6%89%93%E4%B8%80%E4%B8%AA%E4%B8%8D%E5%90%B1%E5%A3%B0) — 774.2万
39. [武契奇全票当选前进党新任主席](https://www.douyin.com/search/%E6%AD%A6%E5%A5%91%E5%A5%87%E5%85%A8%E7%A5%A8%E5%BD%93%E9%80%89%E5%89%8D%E8%BF%9B%E5%85%9A%E6%96%B0%E4%BB%BB%E4%B8%BB%E5%B8%AD) — 774万
40. [老师老师怎么学习才能提高成绩](https://www.douyin.com/search/%E8%80%81%E5%B8%88%E8%80%81%E5%B8%88%E6%80%8E%E4%B9%88%E5%AD%A6%E4%B9%A0%E6%89%8D%E8%83%BD%E6%8F%90%E9%AB%98%E6%88%90%E7%BB%A9) — 773.9万
41. [白小纯称不敢和青稚沟通](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%A7%B0%E4%B8%8D%E6%95%A2%E5%92%8C%E9%9D%92%E7%A8%9A%E6%B2%9F%E9%80%9A) — 773.7万
42. [抖音热点记忆2026](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E7%83%AD%E7%82%B9%E8%AE%B0%E5%BF%862026) — 773.5万
43. [千万不要把我甩在你身后边](https://www.douyin.com/search/%E5%8D%83%E4%B8%87%E4%B8%8D%E8%A6%81%E6%8A%8A%E6%88%91%E7%94%A9%E5%9C%A8%E4%BD%A0%E8%BA%AB%E5%90%8E%E8%BE%B9) — 773.3万
44. [你的王来了手势舞挑战](https://www.douyin.com/search/%E4%BD%A0%E7%9A%84%E7%8E%8B%E6%9D%A5%E4%BA%86%E6%89%8B%E5%8A%BF%E8%88%9E%E6%8C%91%E6%88%98) — 773.2万
45. [东北冰浮堪称抗冻挑战](https://www.douyin.com/search/%E4%B8%9C%E5%8C%97%E5%86%B0%E6%B5%AE%E5%A0%AA%E7%A7%B0%E6%8A%97%E5%86%BB%E6%8C%91%E6%88%98) — 772.7万
46. [赵露思冬日暖光胡同随拍](https://www.douyin.com/search/%E8%B5%B5%E9%9C%B2%E6%80%9D%E5%86%AC%E6%97%A5%E6%9A%96%E5%85%89%E8%83%A1%E5%90%8C%E9%9A%8F%E6%8B%8D) — 772.6万
47. [声生不息第五期舞台](https://www.douyin.com/search/%E5%A3%B0%E7%94%9F%E4%B8%8D%E6%81%AF%E7%AC%AC%E4%BA%94%E6%9C%9F%E8%88%9E%E5%8F%B0) — 772.5万
48. [后浪挑战24小时集体搬家](https://www.douyin.com/search/%E5%90%8E%E6%B5%AA%E6%8C%91%E6%88%9824%E5%B0%8F%E6%97%B6%E9%9B%86%E4%BD%93%E6%90%AC%E5%AE%B6) — 772.1万
49. [穿搭反叛美学](https://www.douyin.com/search/%E7%A9%BF%E6%90%AD%E5%8F%8D%E5%8F%9B%E7%BE%8E%E5%AD%A6) — 772万
50. [就好像你曾在我隔壁的班级](https://www.douyin.com/search/%E5%B0%B1%E5%A5%BD%E5%83%8F%E4%BD%A0%E6%9B%BE%E5%9C%A8%E6%88%91%E9%9A%94%E5%A3%81%E7%9A%84%E7%8F%AD%E7%BA%A7) — 771.7万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-19.md)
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
