# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-13 21:54**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [孙颖莎夺冠](https://s.weibo.com/weibo?q=%E5%AD%99%E9%A2%96%E8%8E%8E%E5%A4%BA%E5%86%A0) — 151.7万 · 新
2. [国家公祭日](https://s.weibo.com/weibo?q=%E5%9B%BD%E5%AE%B6%E5%85%AC%E7%A5%AD%E6%97%A5) — 106万 · 新
3. [孙颖莎vs王艺迪决赛](https://s.weibo.com/weibo?q=%23%E5%AD%99%E9%A2%96%E8%8E%8Evs%E7%8E%8B%E8%89%BA%E8%BF%AA%E5%86%B3%E8%B5%9B%23) — 87.8万 · 新
4. [抖音年度](https://s.weibo.com/weibo?q=%E6%8A%96%E9%9F%B3%E5%B9%B4%E5%BA%A6) — 75.7万 · 新
5. [中央经济工作会议五个深意](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%A4%AE%E7%BB%8F%E6%B5%8E%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%E4%BA%94%E4%B8%AA%E6%B7%B1%E6%84%8F%23) — 74.3万 · 新
6. [专家解读中央经济工作会议](https://s.weibo.com/weibo?q=%23%E4%B8%93%E5%AE%B6%E8%A7%A3%E8%AF%BB%E4%B8%AD%E5%A4%AE%E7%BB%8F%E6%B5%8E%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%23) — 59.4万
7. [英国首相囤大量水和狗粮备战风险](https://s.weibo.com/weibo?q=%23%E8%8B%B1%E5%9B%BD%E9%A6%96%E7%9B%B8%E5%9B%A4%E5%A4%A7%E9%87%8F%E6%B0%B4%E5%92%8C%E7%8B%97%E7%B2%AE%E5%A4%87%E6%88%98%E9%A3%8E%E9%99%A9%23) — 53.4万 · 新
8. [医保不再为价高药多付费](https://s.weibo.com/weibo?q=%23%E5%8C%BB%E4%BF%9D%E4%B8%8D%E5%86%8D%E4%B8%BA%E4%BB%B7%E9%AB%98%E8%8D%AF%E5%A4%9A%E4%BB%98%E8%B4%B9%23) — 37万
9. [仅3C认证的充电宝或不能登机](https://s.weibo.com/weibo?q=%23%E4%BB%853C%E8%AE%A4%E8%AF%81%E7%9A%84%E5%85%85%E7%94%B5%E5%AE%9D%E6%88%96%E4%B8%8D%E8%83%BD%E7%99%BB%E6%9C%BA%23) — 33.1万
10. [云初令删掉了施暴镜头](https://s.weibo.com/weibo?q=%23%E4%BA%91%E5%88%9D%E4%BB%A4%E5%88%A0%E6%8E%89%E4%BA%86%E6%96%BD%E6%9A%B4%E9%95%9C%E5%A4%B4%23) — 32万 · 新
11. [南京大屠杀](https://s.weibo.com/weibo?q=%E5%8D%97%E4%BA%AC%E5%A4%A7%E5%B1%A0%E6%9D%80) — 31.2万 · 新
12. [十年真爆剧没有现偶](https://s.weibo.com/weibo?q=%23%E5%8D%81%E5%B9%B4%E7%9C%9F%E7%88%86%E5%89%A7%E6%B2%A1%E6%9C%89%E7%8E%B0%E5%81%B6%23) — 31.1万 · 剧集
13. [奥迪A4L跌到19.5万](https://s.weibo.com/weibo?q=%E5%A5%A5%E8%BF%AAA4L%E8%B7%8C%E5%88%B019.5%E4%B8%87) — 30.6万
14. [中国航空航天持续突破](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E8%88%AA%E7%A9%BA%E8%88%AA%E5%A4%A9%E6%8C%81%E7%BB%AD%E7%AA%81%E7%A0%B4%23) — 30.6万 · 新
15. [星光大赏各剧组出席演员](https://s.weibo.com/weibo?q=%23%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E5%90%84%E5%89%A7%E7%BB%84%E5%87%BA%E5%B8%AD%E6%BC%94%E5%91%98%23) — 30.4万 · 盛典
16. [曝娜然婚纱价格一万多](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%A8%9C%E7%84%B6%E5%A9%9A%E7%BA%B1%E4%BB%B7%E6%A0%BC%E4%B8%80%E4%B8%87%E5%A4%9A%23) — 30.3万 · 热
17. [网传乘风2027确认嘉宾](https://s.weibo.com/weibo?q=%23%E7%BD%91%E4%BC%A0%E4%B9%98%E9%A3%8E2027%E7%A1%AE%E8%AE%A4%E5%98%89%E5%AE%BE%23) — 30.2万 · 新
18. [金晨综艺效果口碑](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%99%A8%E7%BB%BC%E8%89%BA%E6%95%88%E6%9E%9C%E5%8F%A3%E7%A2%91%23) — 30.1万 · 热
19. [观众喊孙颖莎王艺迪都加油](https://s.weibo.com/weibo?q=%23%E8%A7%82%E4%BC%97%E5%96%8A%E5%AD%99%E9%A2%96%E8%8E%8E%E7%8E%8B%E8%89%BA%E8%BF%AA%E9%83%BD%E5%8A%A0%E6%B2%B9%23) — 29.9万 · 新
20. [曝友且仅友拟邀阵容](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%8F%8B%E4%B8%94%E4%BB%85%E5%8F%8B%E6%8B%9F%E9%82%80%E9%98%B5%E5%AE%B9%23) — 29.7万 · 新
21. [现在就出发5原班人马2027回归](https://s.weibo.com/weibo?q=%23%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%915%E5%8E%9F%E7%8F%AD%E4%BA%BA%E9%A9%AC2027%E5%9B%9E%E5%BD%92%23) — 29.6万 · 综艺
22. [后会友期](https://s.weibo.com/weibo?q=%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F) — 29.5万 · 沸
23. [刘诗雯为孙颖莎王艺迪决赛挑边](https://s.weibo.com/weibo?q=%23%E5%88%98%E8%AF%97%E9%9B%AF%E4%B8%BA%E5%AD%99%E9%A2%96%E8%8E%8E%E7%8E%8B%E8%89%BA%E8%BF%AA%E5%86%B3%E8%B5%9B%E6%8C%91%E8%BE%B9%23) — 29.4万 · 新
24. [冯骥评GPT6.3 5分钟搓王者](https://s.weibo.com/weibo?q=%E5%86%AF%E9%AA%A5%E8%AF%84GPT6.3+5%E5%88%86%E9%92%9F%E6%90%93%E7%8E%8B%E8%80%85) — 29.2万
25. [霸座女子所谓养128人是信口雌黄](https://s.weibo.com/weibo?q=%23%E9%9C%B8%E5%BA%A7%E5%A5%B3%E5%AD%90%E6%89%80%E8%B0%93%E5%85%BB128%E4%BA%BA%E6%98%AF%E4%BF%A1%E5%8F%A3%E9%9B%8C%E9%BB%84%23) — 29.1万 · 新
26. [张元英冒雨主持](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E5%85%83%E8%8B%B1%E5%86%92%E9%9B%A8%E4%B8%BB%E6%8C%81%23) — 29万 · 新
27. [为什么婚后经济会更紧张](https://s.weibo.com/weibo?q=%E4%B8%BA%E4%BB%80%E4%B9%88%E5%A9%9A%E5%90%8E%E7%BB%8F%E6%B5%8E%E4%BC%9A%E6%9B%B4%E7%B4%A7%E5%BC%A0) — 28.8万
28. [现在就出发5](https://s.weibo.com/weibo?q=%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%915) — 28.6万 · 综艺
29. [煮荷包蛋千万不要水开直接放锅里](https://s.weibo.com/weibo?q=%23%E7%85%AE%E8%8D%B7%E5%8C%85%E8%9B%8B%E5%8D%83%E4%B8%87%E4%B8%8D%E8%A6%81%E6%B0%B4%E5%BC%80%E7%9B%B4%E6%8E%A5%E6%94%BE%E9%94%85%E9%87%8C%23) — 28.5万 · 新
30. [国家提级管控的普瑞巴林竟随意兜售](https://s.weibo.com/weibo?q=%23%E5%9B%BD%E5%AE%B6%E6%8F%90%E7%BA%A7%E7%AE%A1%E6%8E%A7%E7%9A%84%E6%99%AE%E7%91%9E%E5%B7%B4%E6%9E%97%E7%AB%9F%E9%9A%8F%E6%84%8F%E5%85%9C%E5%94%AE%23) — 28.4万 · 新
31. [肠癌来临时上厕所会有4个异常](https://s.weibo.com/weibo?q=%23%E8%82%A0%E7%99%8C%E6%9D%A5%E4%B8%B4%E6%97%B6%E4%B8%8A%E5%8E%95%E6%89%80%E4%BC%9A%E6%9C%894%E4%B8%AA%E5%BC%82%E5%B8%B8%23) — 28.2万 · 新
32. [医保局通报集采药支付新规](https://s.weibo.com/weibo?q=%23%E5%8C%BB%E4%BF%9D%E5%B1%80%E9%80%9A%E6%8A%A5%E9%9B%86%E9%87%87%E8%8D%AF%E6%94%AF%E4%BB%98%E6%96%B0%E8%A7%84%23) — 28.2万
33. [王一博素颜穿人字拖](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E4%B8%80%E5%8D%9A%E7%B4%A0%E9%A2%9C%E7%A9%BF%E4%BA%BA%E5%AD%97%E6%8B%96%23) — 28万 · 新
34. [买黄金是有风险的](https://s.weibo.com/weibo?q=%23%E4%B9%B0%E9%BB%84%E9%87%91%E6%98%AF%E6%9C%89%E9%A3%8E%E9%99%A9%E7%9A%84%23) — 27.6万
35. [内娱流量是不是老龄化了](https://s.weibo.com/weibo?q=%23%E5%86%85%E5%A8%B1%E6%B5%81%E9%87%8F%E6%98%AF%E4%B8%8D%E6%98%AF%E8%80%81%E9%BE%84%E5%8C%96%E4%BA%86%23) — 27.5万
36. [蔡徐坤病了](https://s.weibo.com/weibo?q=%E8%94%A1%E5%BE%90%E5%9D%A4%E7%97%85%E4%BA%86) — 26.8万 · 新
37. [任达华观战孙颖莎王艺迪决赛](https://s.weibo.com/weibo?q=%23%E4%BB%BB%E8%BE%BE%E5%8D%8E%E8%A7%82%E6%88%98%E5%AD%99%E9%A2%96%E8%8E%8E%E7%8E%8B%E8%89%BA%E8%BF%AA%E5%86%B3%E8%B5%9B%23) — 25.6万 · 新
38. [张伦硕说王嘉尔病得比较严重](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E4%BC%A6%E7%A1%95%E8%AF%B4%E7%8E%8B%E5%98%89%E5%B0%94%E7%97%85%E5%BE%97%E6%AF%94%E8%BE%83%E4%B8%A5%E9%87%8D%23) — 24.5万 · 新
39. [女子回国发现鞋底藏寄居蟹上报海关](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E5%9B%9E%E5%9B%BD%E5%8F%91%E7%8E%B0%E9%9E%8B%E5%BA%95%E8%97%8F%E5%AF%84%E5%B1%85%E8%9F%B9%E4%B8%8A%E6%8A%A5%E6%B5%B7%E5%85%B3%23) — 20.9万
40. [劳力士绿金迪从120万跌到41万](https://s.weibo.com/weibo?q=%E5%8A%B3%E5%8A%9B%E5%A3%AB%E7%BB%BF%E9%87%91%E8%BF%AA%E4%BB%8E120%E4%B8%87%E8%B7%8C%E5%88%B041%E4%B8%87) — 20.6万 · 新
41. [坐飞机带充电宝要求再升级](https://s.weibo.com/weibo?q=%23%E5%9D%90%E9%A3%9E%E6%9C%BA%E5%B8%A6%E5%85%85%E7%94%B5%E5%AE%9D%E8%A6%81%E6%B1%82%E5%86%8D%E5%8D%87%E7%BA%A7%23) — 20.3万
42. [蔡徐坤ins道歉](https://s.weibo.com/weibo?q=%23%E8%94%A1%E5%BE%90%E5%9D%A4ins%E9%81%93%E6%AD%89%23) — 20万 · 新
43. [发明这个烤肉吃法的人是天才](https://s.weibo.com/weibo?q=%E5%8F%91%E6%98%8E%E8%BF%99%E4%B8%AA%E7%83%A4%E8%82%89%E5%90%83%E6%B3%95%E7%9A%84%E4%BA%BA%E6%98%AF%E5%A4%A9%E6%89%8D) — 20万
44. [孟子义 我不吃生的东西了](https://s.weibo.com/weibo?q=%E5%AD%9F%E5%AD%90%E4%B9%89+%E6%88%91%E4%B8%8D%E5%90%83%E7%94%9F%E7%9A%84%E4%B8%9C%E8%A5%BF%E4%BA%86) — 19.7万
45. [没想到郭晶晶家的厨房也这么小](https://s.weibo.com/weibo?q=%23%E6%B2%A1%E6%83%B3%E5%88%B0%E9%83%AD%E6%99%B6%E6%99%B6%E5%AE%B6%E7%9A%84%E5%8E%A8%E6%88%BF%E4%B9%9F%E8%BF%99%E4%B9%88%E5%B0%8F%23) — 19.3万
46. [网友港迪偶遇娜然妈妈和妹妹](https://s.weibo.com/weibo?q=%23%E7%BD%91%E5%8F%8B%E6%B8%AF%E8%BF%AA%E5%81%B6%E9%81%87%E5%A8%9C%E7%84%B6%E5%A6%88%E5%A6%88%E5%92%8C%E5%A6%B9%E5%A6%B9%23) — 18.8万 · 新
47. [感觉田曦薇王安宇可以参加友且仅友](https://s.weibo.com/weibo?q=%23%E6%84%9F%E8%A7%89%E7%94%B0%E6%9B%A6%E8%96%87%E7%8E%8B%E5%AE%89%E5%AE%87%E5%8F%AF%E4%BB%A5%E5%8F%82%E5%8A%A0%E5%8F%8B%E4%B8%94%E4%BB%85%E5%8F%8B%23) — 18.5万
48. [郭晶晶和霍启刚几乎不吵架](https://s.weibo.com/weibo?q=%23%E9%83%AD%E6%99%B6%E6%99%B6%E5%92%8C%E9%9C%8D%E5%90%AF%E5%88%9A%E5%87%A0%E4%B9%8E%E4%B8%8D%E5%90%B5%E6%9E%B6%23) — 18.3万 · 新
49. [王楚钦说雨果赢球实至名归](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E9%92%A6%E8%AF%B4%E9%9B%A8%E6%9E%9C%E8%B5%A2%E7%90%83%E5%AE%9E%E8%87%B3%E5%90%8D%E5%BD%92%23) — 18.2万 · 新
50. [世界乒联恭喜孙颖莎王艺迪](https://s.weibo.com/weibo?q=%23%E4%B8%96%E7%95%8C%E4%B9%92%E8%81%94%E6%81%AD%E5%96%9C%E5%AD%99%E9%A2%96%E8%8E%8E%E7%8E%8B%E8%89%BA%E8%BF%AA%23) — 18.1万 · 新

### 抖音

1. [我的冬日雪景已上线](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%86%AC%E6%97%A5%E9%9B%AA%E6%99%AF%E5%B7%B2%E4%B8%8A%E7%BA%BF) — 1212.8万
2. [盘点航展多国飞行队名场面](https://www.douyin.com/search/%E7%9B%98%E7%82%B9%E8%88%AA%E5%B1%95%E5%A4%9A%E5%9B%BD%E9%A3%9E%E8%A1%8C%E9%98%9F%E5%90%8D%E5%9C%BA%E9%9D%A2) — 1210.5万
3. [中国为全球经济注入新动能](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E4%B8%BA%E5%85%A8%E7%90%83%E7%BB%8F%E6%B5%8E%E6%B3%A8%E5%85%A5%E6%96%B0%E5%8A%A8%E8%83%BD) — 1206.5万
4. [习近平赴美国出席G20峰会](https://www.douyin.com/search/%E4%B9%A0%E8%BF%91%E5%B9%B3%E8%B5%B4%E7%BE%8E%E5%9B%BD%E5%87%BA%E5%B8%ADG20%E5%B3%B0%E4%BC%9A) — 1176.4万
5. [四级翻译 一方有难八方支援](https://www.douyin.com/search/%E5%9B%9B%E7%BA%A7%E7%BF%BB%E8%AF%91%20%E4%B8%80%E6%96%B9%E6%9C%89%E9%9A%BE%E5%85%AB%E6%96%B9%E6%94%AF%E6%8F%B4) — 1138.7万
6. [四个关键问题带你了解G20](https://www.douyin.com/search/%E5%9B%9B%E4%B8%AA%E5%85%B3%E9%94%AE%E9%97%AE%E9%A2%98%E5%B8%A6%E4%BD%A0%E4%BA%86%E8%A7%A3G20) — 1127.8万
7. [柬埔寨整治网赌电诈关停49家赌场](https://www.douyin.com/search/%E6%9F%AC%E5%9F%94%E5%AF%A8%E6%95%B4%E6%B2%BB%E7%BD%91%E8%B5%8C%E7%94%B5%E8%AF%88%E5%85%B3%E5%81%9C49%E5%AE%B6%E8%B5%8C%E5%9C%BA) — 1064万
8. [韩系高级感出片穿搭](https://www.douyin.com/search/%E9%9F%A9%E7%B3%BB%E9%AB%98%E7%BA%A7%E6%84%9F%E5%87%BA%E7%89%87%E7%A9%BF%E6%90%AD) — 1060.3万
9. [塞尔维亚爆炸已致11死](https://www.douyin.com/search/%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E7%88%86%E7%82%B8%E5%B7%B2%E8%87%B411%E6%AD%BB) — 933.9万
10. [在阿勒泰这样玩雪才有意思](https://www.douyin.com/search/%E5%9C%A8%E9%98%BF%E5%8B%92%E6%B3%B0%E8%BF%99%E6%A0%B7%E7%8E%A9%E9%9B%AA%E6%89%8D%E6%9C%89%E6%84%8F%E6%80%9D) — 921.6万
11. [共享中国高质量发展新机遇](https://www.douyin.com/search/%E5%85%B1%E4%BA%AB%E4%B8%AD%E5%9B%BD%E9%AB%98%E8%B4%A8%E9%87%8F%E5%8F%91%E5%B1%95%E6%96%B0%E6%9C%BA%E9%81%87) — 921.6万
12. [穿了和穿搭是两回事](https://www.douyin.com/search/%E7%A9%BF%E4%BA%86%E5%92%8C%E7%A9%BF%E6%90%AD%E6%98%AF%E4%B8%A4%E5%9B%9E%E4%BA%8B) — 919.9万
13. [加快推进“六张网”规划建设](https://www.douyin.com/search/%E5%8A%A0%E5%BF%AB%E6%8E%A8%E8%BF%9B%E2%80%9C%E5%85%AD%E5%BC%A0%E7%BD%91%E2%80%9D%E8%A7%84%E5%88%92%E5%BB%BA%E8%AE%BE) — 919.5万
14. [吕德华英雄会S2冠军之争](https://www.douyin.com/search/%E5%90%95%E5%BE%B7%E5%8D%8E%E8%8B%B1%E9%9B%84%E4%BC%9AS2%E5%86%A0%E5%86%9B%E4%B9%8B%E4%BA%89) — 919.3万
15. [塞尔维亚防长回应爆炸事件性质](https://www.douyin.com/search/%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E9%98%B2%E9%95%BF%E5%9B%9E%E5%BA%94%E7%88%86%E7%82%B8%E4%BA%8B%E4%BB%B6%E6%80%A7%E8%B4%A8) — 919.3万
16. [万能美萌围巾系法](https://www.douyin.com/search/%E4%B8%87%E8%83%BD%E7%BE%8E%E8%90%8C%E5%9B%B4%E5%B7%BE%E7%B3%BB%E6%B3%95) — 917.6万
17. [王楚钦孙颖莎获总决赛混双冠军](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A6%E5%AD%99%E9%A2%96%E8%8E%8E%E8%8E%B7%E6%80%BB%E5%86%B3%E8%B5%9B%E6%B7%B7%E5%8F%8C%E5%86%A0%E5%86%9B) — 914.6万
18. [人血白蛋白能增强免疫力吗](https://www.douyin.com/search/%E4%BA%BA%E8%A1%80%E7%99%BD%E8%9B%8B%E7%99%BD%E8%83%BD%E5%A2%9E%E5%BC%BA%E5%85%8D%E7%96%AB%E5%8A%9B%E5%90%97) — 911.9万
19. [孙颖莎王艺迪会师决赛](https://www.douyin.com/search/%E5%AD%99%E9%A2%96%E8%8E%8E%E7%8E%8B%E8%89%BA%E8%BF%AA%E4%BC%9A%E5%B8%88%E5%86%B3%E8%B5%9B) — 911.9万
20. [芒市这趟不赶景点赶饭点](https://www.douyin.com/search/%E8%8A%92%E5%B8%82%E8%BF%99%E8%B6%9F%E4%B8%8D%E8%B5%B6%E6%99%AF%E7%82%B9%E8%B5%B6%E9%A5%AD%E7%82%B9) — 911万
21. [LEV战胜AG夺冠](https://www.douyin.com/search/LEV%E6%88%98%E8%83%9CAG%E5%A4%BA%E5%86%A0) — 910.3万
22. [普京与特朗普通话谈新年停火](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E4%B8%8E%E7%89%B9%E6%9C%97%E6%99%AE%E9%80%9A%E8%AF%9D%E8%B0%88%E6%96%B0%E5%B9%B4%E5%81%9C%E7%81%AB) — 909.1万
23. [南京大屠杀死难者国家公祭日](https://www.douyin.com/search/%E5%8D%97%E4%BA%AC%E5%A4%A7%E5%B1%A0%E6%9D%80%E6%AD%BB%E9%9A%BE%E8%80%85%E5%9B%BD%E5%AE%B6%E5%85%AC%E7%A5%AD%E6%97%A5) — 908.2万
24. [浙BA苍南战胜临海](https://www.douyin.com/search/%E6%B5%99BA%E8%8B%8D%E5%8D%97%E6%88%98%E8%83%9C%E4%B8%B4%E6%B5%B7) — 908.2万
25. [王嘉尔突发不适成都演唱会取消](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E7%AA%81%E5%8F%91%E4%B8%8D%E9%80%82%E6%88%90%E9%83%BD%E6%BC%94%E5%94%B1%E4%BC%9A%E5%8F%96%E6%B6%88) — 908.1万
26. [UFC335洛佩斯58秒KO奥利维拉](https://www.douyin.com/search/UFC335%E6%B4%9B%E4%BD%A9%E6%96%AF58%E7%A7%92KO%E5%A5%A5%E5%88%A9%E7%BB%B4%E6%8B%89) — 907.8万
27. [湖北将迎大到暴雪局地大暴雪](https://www.douyin.com/search/%E6%B9%96%E5%8C%97%E5%B0%86%E8%BF%8E%E5%A4%A7%E5%88%B0%E6%9A%B4%E9%9B%AA%E5%B1%80%E5%9C%B0%E5%A4%A7%E6%9A%B4%E9%9B%AA) — 906.1万
28. [WTT香港总决赛收官之夜](https://www.douyin.com/search/WTT%E9%A6%99%E6%B8%AF%E6%80%BB%E5%86%B3%E8%B5%9B%E6%94%B6%E5%AE%98%E4%B9%8B%E5%A4%9C) — 905.6万
29. [CFM枪神杯S2总决赛](https://www.douyin.com/search/CFM%E6%9E%AA%E7%A5%9E%E6%9D%AFS2%E6%80%BB%E5%86%B3%E8%B5%9B) — 903.4万
30. [骑士106:116不敌勇士](https://www.douyin.com/search/%E9%AA%91%E5%A3%AB106:116%E4%B8%8D%E6%95%8C%E5%8B%87%E5%A3%AB) — 903.4万
31. [杨瀚森伤愈复出](https://www.douyin.com/search/%E6%9D%A8%E7%80%9A%E6%A3%AE%E4%BC%A4%E6%84%88%E5%A4%8D%E5%87%BA) — 902.8万
32. [王祉怡女单夺冠](https://www.douyin.com/search/%E7%8E%8B%E7%A5%89%E6%80%A1%E5%A5%B3%E5%8D%95%E5%A4%BA%E5%86%A0) — 902.5万
33. [我的脑袋住着一座游乐园](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E8%84%91%E8%A2%8B%E4%BD%8F%E7%9D%80%E4%B8%80%E5%BA%A7%E6%B8%B8%E4%B9%90%E5%9B%AD) — 898.8万
34. [王楚钦3:4不敌雨果无缘决赛](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A63:4%E4%B8%8D%E6%95%8C%E9%9B%A8%E6%9E%9C%E6%97%A0%E7%BC%98%E5%86%B3%E8%B5%9B) — 898万
35. [真的没有一个人要吗](https://www.douyin.com/search/%E7%9C%9F%E7%9A%84%E6%B2%A1%E6%9C%89%E4%B8%80%E4%B8%AA%E4%BA%BA%E8%A6%81%E5%90%97) — 896万
36. [尝试驯服油蜡夹克](https://www.douyin.com/search/%E5%B0%9D%E8%AF%95%E9%A9%AF%E6%9C%8D%E6%B2%B9%E8%9C%A1%E5%A4%B9%E5%85%8B) — 873.5万
37. [宇宙中最亮的那颗星我找到了](https://www.douyin.com/search/%E5%AE%87%E5%AE%99%E4%B8%AD%E6%9C%80%E4%BA%AE%E7%9A%84%E9%82%A3%E9%A2%97%E6%98%9F%E6%88%91%E6%89%BE%E5%88%B0%E4%BA%86) — 871.4万
38. [遇到了小时候的自己](https://www.douyin.com/search/%E9%81%87%E5%88%B0%E4%BA%86%E5%B0%8F%E6%97%B6%E5%80%99%E7%9A%84%E8%87%AA%E5%B7%B1) — 855.4万
39. [秋冬女生的年度风格穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%A5%B3%E7%94%9F%E7%9A%84%E5%B9%B4%E5%BA%A6%E9%A3%8E%E6%A0%BC%E7%A9%BF%E6%90%AD) — 849.8万
40. [黑帮来了个甜心老大](https://www.douyin.com/search/%E9%BB%91%E5%B8%AE%E6%9D%A5%E4%BA%86%E4%B8%AA%E7%94%9C%E5%BF%83%E8%80%81%E5%A4%A7) — 848万
41. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 847万
42. [王楚然进行曲翻跳](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E7%84%B6%E8%BF%9B%E8%A1%8C%E6%9B%B2%E7%BF%BB%E8%B7%B3) — 845万
43. [河南迎新一轮雨雪](https://www.douyin.com/search/%E6%B2%B3%E5%8D%97%E8%BF%8E%E6%96%B0%E4%B8%80%E8%BD%AE%E9%9B%A8%E9%9B%AA) — 820万
44. [云初自证堪比滴血认亲](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E8%87%AA%E8%AF%81%E5%A0%AA%E6%AF%94%E6%BB%B4%E8%A1%80%E8%AE%A4%E4%BA%B2) — 819.3万
45. [霍启刚现身霍启山婚礼迎接宾客](https://www.douyin.com/search/%E9%9C%8D%E5%90%AF%E5%88%9A%E7%8E%B0%E8%BA%AB%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A9%9A%E7%A4%BC%E8%BF%8E%E6%8E%A5%E5%AE%BE%E5%AE%A2) — 817万
46. [云初令楚翊的暗恋太明显了](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E6%A5%9A%E7%BF%8A%E7%9A%84%E6%9A%97%E6%81%8B%E5%A4%AA%E6%98%8E%E6%98%BE%E4%BA%86) — 815.3万
47. [甲亢哥世界第一高桥蹦极](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E4%B8%96%E7%95%8C%E7%AC%AC%E4%B8%80%E9%AB%98%E6%A1%A5%E8%B9%A6%E6%9E%81) — 812.9万
48. [甲亢哥体验贵州传统婚礼](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E4%BD%93%E9%AA%8C%E8%B4%B5%E5%B7%9E%E4%BC%A0%E7%BB%9F%E5%A9%9A%E7%A4%BC) — 806.4万
49. [三角洲纵横巅峰赛省钱配装焚决](https://www.douyin.com/search/%E4%B8%89%E8%A7%92%E6%B4%B2%E7%BA%B5%E6%A8%AA%E5%B7%85%E5%B3%B0%E8%B5%9B%E7%9C%81%E9%92%B1%E9%85%8D%E8%A3%85%E7%84%9A%E5%86%B3) — 802.8万
50. [终于等到虞书欣不够名台词](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E7%AD%89%E5%88%B0%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%B8%8D%E5%A4%9F%E5%90%8D%E5%8F%B0%E8%AF%8D) — 798.9万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-13.md)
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
