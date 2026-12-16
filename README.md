# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-17 03:09**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [外卖员回应雪天别点外卖](https://s.weibo.com/weibo?q=%23%E5%A4%96%E5%8D%96%E5%91%98%E5%9B%9E%E5%BA%94%E9%9B%AA%E5%A4%A9%E5%88%AB%E7%82%B9%E5%A4%96%E5%8D%96%23) — 15.7万 · 热
2. [RSG积分](https://s.weibo.com/weibo?q=%23RSG%E7%A7%AF%E5%88%86%23) — 15.5万 · 新
3. [两场峰会中国主张如一](https://s.weibo.com/weibo?q=%23%E4%B8%A4%E5%9C%BA%E5%B3%B0%E4%BC%9A%E4%B8%AD%E5%9B%BD%E4%B8%BB%E5%BC%A0%E5%A6%82%E4%B8%80%23) — 14.6万
4. [复联5 滥用死亡](https://s.weibo.com/weibo?q=%E5%A4%8D%E8%81%945+%E6%BB%A5%E7%94%A8%E6%AD%BB%E4%BA%A1) — 14.1万 · 电影
5. [甲亢哥弟弟沉迷中式零食吃不停](https://s.weibo.com/weibo?q=%23%E7%94%B2%E4%BA%A2%E5%93%A5%E5%BC%9F%E5%BC%9F%E6%B2%89%E8%BF%B7%E4%B8%AD%E5%BC%8F%E9%9B%B6%E9%A3%9F%E5%90%83%E4%B8%8D%E5%81%9C%23) — 13.8万 · 新
6. [李雪琴脸没什么变化只有身体瘦了](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E9%9B%AA%E7%90%B4%E8%84%B8%E6%B2%A1%E4%BB%80%E4%B9%88%E5%8F%98%E5%8C%96%E5%8F%AA%E6%9C%89%E8%BA%AB%E4%BD%93%E7%98%A6%E4%BA%86%23) — 13.3万 · 热
7. [关晓彤被李佳琦的狗震惊了](https://s.weibo.com/weibo?q=%23%E5%85%B3%E6%99%93%E5%BD%A4%E8%A2%AB%E6%9D%8E%E4%BD%B3%E7%90%A6%E7%9A%84%E7%8B%97%E9%9C%87%E6%83%8A%E4%BA%86%23) — 11.4万
8. [复仇者联盟5真是塑料感满满](https://s.weibo.com/weibo?q=%23%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E7%9C%9F%E6%98%AF%E5%A1%91%E6%96%99%E6%84%9F%E6%BB%A1%E6%BB%A1%23) — 11.3万 · 电影
9. [民航局回应充电宝新规](https://s.weibo.com/weibo?q=%23%E6%B0%91%E8%88%AA%E5%B1%80%E5%9B%9E%E5%BA%94%E5%85%85%E7%94%B5%E5%AE%9D%E6%96%B0%E8%A7%84%23) — 10.3万
10. [TEC无缘刺激杯决赛](https://s.weibo.com/weibo?q=%23TEC%E6%97%A0%E7%BC%98%E5%88%BA%E6%BF%80%E6%9D%AF%E5%86%B3%E8%B5%9B%23) — 9.8万 · 沸
11. [33svan回应](https://s.weibo.com/weibo?q=%2333svan%E5%9B%9E%E5%BA%94%23) — 9万 · 热
12. [女子带狗吃自助火锅门店永久关停](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E5%B8%A6%E7%8B%97%E5%90%83%E8%87%AA%E5%8A%A9%E7%81%AB%E9%94%85%E9%97%A8%E5%BA%97%E6%B0%B8%E4%B9%85%E5%85%B3%E5%81%9C%23) — 8.3万 · 热
13. [博主晒百万捐款截图实际捐一毛](https://s.weibo.com/weibo?q=%23%E5%8D%9A%E4%B8%BB%E6%99%92%E7%99%BE%E4%B8%87%E6%8D%90%E6%AC%BE%E6%88%AA%E5%9B%BE%E5%AE%9E%E9%99%85%E6%8D%90%E4%B8%80%E6%AF%9B%23) — 7.9万
14. [体坛超话](https://s.weibo.com/weibo?q=%E4%BD%93%E5%9D%9B%E8%B6%85%E8%AF%9D) — 7.8万
15. [刺激杯青稚看白小纯](https://s.weibo.com/weibo?q=%23%E5%88%BA%E6%BF%80%E6%9D%AF%E9%9D%92%E7%A8%9A%E7%9C%8B%E7%99%BD%E5%B0%8F%E7%BA%AF%23) — 7.5万 · 新
16. [Suk回应TEC无缘刺激杯决赛](https://s.weibo.com/weibo?q=%23Suk%E5%9B%9E%E5%BA%94TEC%E6%97%A0%E7%BC%98%E5%88%BA%E6%BF%80%E6%9D%AF%E5%86%B3%E8%B5%9B%23) — 7.4万
17. [李雪琴张月的身形](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E9%9B%AA%E7%90%B4%E5%BC%A0%E6%9C%88%E7%9A%84%E8%BA%AB%E5%BD%A2%23) — 7.1万
18. [3纯](https://s.weibo.com/weibo?q=3%E7%BA%AF) — 6.9万
19. [台独遭当头暴击](https://s.weibo.com/weibo?q=%23%E5%8F%B0%E7%8B%AC%E9%81%AD%E5%BD%93%E5%A4%B4%E6%9A%B4%E5%87%BB%23) — 6.8万
20. [白小纯咚咚最后一把连追14分](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%92%9A%E5%92%9A%E6%9C%80%E5%90%8E%E4%B8%80%E6%8A%8A%E8%BF%9E%E8%BF%BD14%E5%88%86%23) — 6.7万
21. [手握5部以上爆剧的演员](https://s.weibo.com/weibo?q=%23%E6%89%8B%E6%8F%A15%E9%83%A8%E4%BB%A5%E4%B8%8A%E7%88%86%E5%89%A7%E7%9A%84%E6%BC%94%E5%91%98%23) — 6.6万 · 热
22. [章莹颖父母仍在小红书直播带货](https://s.weibo.com/weibo?q=%E7%AB%A0%E8%8E%B9%E9%A2%96%E7%88%B6%E6%AF%8D%E4%BB%8D%E5%9C%A8%E5%B0%8F%E7%BA%A2%E4%B9%A6%E7%9B%B4%E6%92%AD%E5%B8%A6%E8%B4%A7) — 6.6万
23. [看似在控糖实则巨升糖的食物](https://s.weibo.com/weibo?q=%23%E7%9C%8B%E4%BC%BC%E5%9C%A8%E6%8E%A7%E7%B3%96%E5%AE%9E%E5%88%99%E5%B7%A8%E5%8D%87%E7%B3%96%E7%9A%84%E9%A3%9F%E7%89%A9%23) — 6.6万
24. [咚咚状态](https://s.weibo.com/weibo?q=%23%E5%92%9A%E5%92%9A%E7%8A%B6%E6%80%81%23) — 6.4万
25. [妻子出轨被捉奸第三者携子上门寻衅](https://s.weibo.com/weibo?q=%23%E5%A6%BB%E5%AD%90%E5%87%BA%E8%BD%A8%E8%A2%AB%E6%8D%89%E5%A5%B8%E7%AC%AC%E4%B8%89%E8%80%85%E6%90%BA%E5%AD%90%E4%B8%8A%E9%97%A8%E5%AF%BB%E8%A1%85%23) — 6.1万
26. [男子捉奸连捅情夫12刀获刑14年](https://s.weibo.com/weibo?q=%E7%94%B7%E5%AD%90%E6%8D%89%E5%A5%B8%E8%BF%9E%E6%8D%85%E6%83%85%E5%A4%AB12%E5%88%80%E8%8E%B7%E5%88%9114%E5%B9%B4) — 6万
27. [镜头转到董洁的时候](https://s.weibo.com/weibo?q=%23%E9%95%9C%E5%A4%B4%E8%BD%AC%E5%88%B0%E8%91%A3%E6%B4%81%E7%9A%84%E6%97%B6%E5%80%99%23) — 5.3万
28. [脂肪肝发展到肝癌只有4步](https://s.weibo.com/weibo?q=%23%E8%84%82%E8%82%AA%E8%82%9D%E5%8F%91%E5%B1%95%E5%88%B0%E8%82%9D%E7%99%8C%E5%8F%AA%E6%9C%894%E6%AD%A5%23) — 5.1万
29. [关注甘肃会宁地震救援](https://s.weibo.com/weibo?q=%23%E5%85%B3%E6%B3%A8%E7%94%98%E8%82%83%E4%BC%9A%E5%AE%81%E5%9C%B0%E9%9C%87%E6%95%91%E6%8F%B4%23) — 5.1万
30. [孙颖莎明年瞄准更重要赛事](https://s.weibo.com/weibo?q=%23%E5%AD%99%E9%A2%96%E8%8E%8E%E6%98%8E%E5%B9%B4%E7%9E%84%E5%87%86%E6%9B%B4%E9%87%8D%E8%A6%81%E8%B5%9B%E4%BA%8B%23) — 5万
31. [向太透露霍启山娜然婚礼有几千人去](https://s.weibo.com/weibo?q=%23%E5%90%91%E5%A4%AA%E9%80%8F%E9%9C%B2%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E5%A9%9A%E7%A4%BC%E6%9C%89%E5%87%A0%E5%8D%83%E4%BA%BA%E5%8E%BB%23) — 5万
32. [青稚被夺取淘汰次数最多](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E8%A2%AB%E5%A4%BA%E5%8F%96%E6%B7%98%E6%B1%B0%E6%AC%A1%E6%95%B0%E6%9C%80%E5%A4%9A%23) — 5万
33. [华春莹再度出任外交部新闻发言人](https://s.weibo.com/weibo?q=%23%E5%8D%8E%E6%98%A5%E8%8E%B9%E5%86%8D%E5%BA%A6%E5%87%BA%E4%BB%BB%E5%A4%96%E4%BA%A4%E9%83%A8%E6%96%B0%E9%97%BB%E5%8F%91%E8%A8%80%E4%BA%BA%23) — 5万
34. [瑞幸](https://s.weibo.com/weibo?q=%E7%91%9E%E5%B9%B8) — 4.9万
35. [曝我家那小子合租季嘉宾](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%88%91%E5%AE%B6%E9%82%A3%E5%B0%8F%E5%AD%90%E5%90%88%E7%A7%9F%E5%AD%A3%E5%98%89%E5%AE%BE%23) — 4.8万
36. [1米63女子花39万断骨增高后坐轮椅](https://s.weibo.com/weibo?q=%231%E7%B1%B363%E5%A5%B3%E5%AD%90%E8%8A%B139%E4%B8%87%E6%96%AD%E9%AA%A8%E5%A2%9E%E9%AB%98%E5%90%8E%E5%9D%90%E8%BD%AE%E6%A4%85%23) — 4.7万
37. [高市早苗被35分钟日美会谈泼冷水](https://s.weibo.com/weibo?q=%23%E9%AB%98%E5%B8%82%E6%97%A9%E8%8B%97%E8%A2%AB35%E5%88%86%E9%92%9F%E6%97%A5%E7%BE%8E%E4%BC%9A%E8%B0%88%E6%B3%BC%E5%86%B7%E6%B0%B4%23) — 4.5万
38. [纯稚](https://s.weibo.com/weibo?q=%E7%BA%AF%E7%A8%9A) — 4.5万
39. [体坛](https://s.weibo.com/weibo?q=%E4%BD%93%E5%9D%9B) — 4.4万
40. [父母用孩子身份证买一等座自己坐](https://s.weibo.com/weibo?q=%E7%88%B6%E6%AF%8D%E7%94%A8%E5%AD%A9%E5%AD%90%E8%BA%AB%E4%BB%BD%E8%AF%81%E4%B9%B0%E4%B8%80%E7%AD%89%E5%BA%A7%E8%87%AA%E5%B7%B1%E5%9D%90) — 4.3万
41. [向太回应没去霍启山娜然婚礼酒会](https://s.weibo.com/weibo?q=%23%E5%90%91%E5%A4%AA%E5%9B%9E%E5%BA%94%E6%B2%A1%E5%8E%BB%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E5%A9%9A%E7%A4%BC%E9%85%92%E4%BC%9A%23) — 4.2万
42. [花花直播](https://s.weibo.com/weibo?q=%E8%8A%B1%E8%8A%B1%E7%9B%B4%E6%92%AD) — 4万
43. [TEC粉丝要求33下首发](https://s.weibo.com/weibo?q=TEC%E7%B2%89%E4%B8%9D%E8%A6%81%E6%B1%8233%E4%B8%8B%E9%A6%96%E5%8F%91) — 4万 · 新
44. [45岁前患脂肪肝的人多年后患癌风险更高](https://s.weibo.com/weibo?q=%2345%E5%B2%81%E5%89%8D%E6%82%A3%E8%84%82%E8%82%AA%E8%82%9D%E7%9A%84%E4%BA%BA%E5%A4%9A%E5%B9%B4%E5%90%8E%E6%82%A3%E7%99%8C%E9%A3%8E%E9%99%A9%E6%9B%B4%E9%AB%98%23) — 4万
45. [花花直播热度攀升](https://s.weibo.com/weibo?q=%23%E8%8A%B1%E8%8A%B1%E7%9B%B4%E6%92%AD%E7%83%AD%E5%BA%A6%E6%94%80%E5%8D%87%23) — 4万 · 新
46. [复联5吐槽](https://s.weibo.com/weibo?q=%23%E5%A4%8D%E8%81%945%E5%90%90%E6%A7%BD%23) — 4万 · 新
47. [王一博已续签乐华独家经纪合约](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E4%B8%80%E5%8D%9A%E5%B7%B2%E7%BB%AD%E7%AD%BE%E4%B9%90%E5%8D%8E%E7%8B%AC%E5%AE%B6%E7%BB%8F%E7%BA%AA%E5%90%88%E7%BA%A6%23) — 4万
48. [DeepSeek心理医生让我崩溃](https://s.weibo.com/weibo?q=DeepSeek%E5%BF%83%E7%90%86%E5%8C%BB%E7%94%9F%E8%AE%A9%E6%88%91%E5%B4%A9%E6%BA%83) — 4万
49. [巴基斯坦拥有歼35意味着什么](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E5%9F%BA%E6%96%AF%E5%9D%A6%E6%8B%A5%E6%9C%89%E6%AD%BC35%E6%84%8F%E5%91%B3%E7%9D%80%E4%BB%80%E4%B9%88%23) — 4万
50. [On抽到了Viper](https://s.weibo.com/weibo?q=%23On%E6%8A%BD%E5%88%B0%E4%BA%86Viper%23) — 4万 · 新

### 抖音

1. [约基奇莫兰特双双遭驱逐](https://www.douyin.com/search/%E7%BA%A6%E5%9F%BA%E5%A5%87%E8%8E%AB%E5%85%B0%E7%89%B9%E5%8F%8C%E5%8F%8C%E9%81%AD%E9%A9%B1%E9%80%90) — 1178.5万
2. [巴黎圣日耳曼vs马梅洛迪日落](https://www.douyin.com/search/%E5%B7%B4%E9%BB%8E%E5%9C%A3%E6%97%A5%E8%80%B3%E6%9B%BCvs%E9%A9%AC%E6%A2%85%E6%B4%9B%E8%BF%AA%E6%97%A5%E8%90%BD) — 1111.2万
3. [从这些展会读懂中国机遇](https://www.douyin.com/search/%E4%BB%8E%E8%BF%99%E4%BA%9B%E5%B1%95%E4%BC%9A%E8%AF%BB%E6%87%82%E4%B8%AD%E5%9B%BD%E6%9C%BA%E9%81%87) — 1098.6万
4. [白小纯和平精英刺激杯被淘汰](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%92%8C%E5%B9%B3%E7%B2%BE%E8%8B%B1%E5%88%BA%E6%BF%80%E6%9D%AF%E8%A2%AB%E6%B7%98%E6%B1%B0) — 1094.1万
5. [我的年度总结是吃好玩好](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%80%BB%E7%BB%93%E6%98%AF%E5%90%83%E5%A5%BD%E7%8E%A9%E5%A5%BD) — 1025.8万
6. [一觉醒来抖音火花开花了](https://www.douyin.com/search/%E4%B8%80%E8%A7%89%E9%86%92%E6%9D%A5%E6%8A%96%E9%9F%B3%E7%81%AB%E8%8A%B1%E5%BC%80%E8%8A%B1%E4%BA%86) — 1023.3万
7. [豆包工作日活突破1200万](https://www.douyin.com/search/%E8%B1%86%E5%8C%85%E5%B7%A5%E4%BD%9C%E6%97%A5%E6%B4%BB%E7%AA%81%E7%A0%B41200%E4%B8%87) — 863.1万
8. [哈尔滨冰雪大世界正式开园](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E5%86%B0%E9%9B%AA%E5%A4%A7%E4%B8%96%E7%95%8C%E6%AD%A3%E5%BC%8F%E5%BC%80%E5%9B%AD) — 851.1万
9. [全国产超节点刷新性能纪录](https://www.douyin.com/search/%E5%85%A8%E5%9B%BD%E4%BA%A7%E8%B6%85%E8%8A%82%E7%82%B9%E5%88%B7%E6%96%B0%E6%80%A7%E8%83%BD%E7%BA%AA%E5%BD%95) — 847.5万
10. [好朋友是生活的解药](https://www.douyin.com/search/%E5%A5%BD%E6%9C%8B%E5%8F%8B%E6%98%AF%E7%94%9F%E6%B4%BB%E7%9A%84%E8%A7%A3%E8%8D%AF) — 804.3万
11. [许宏宇用Seedance创作AI短片](https://www.douyin.com/search/%E8%AE%B8%E5%AE%8F%E5%AE%87%E7%94%A8Seedance%E5%88%9B%E4%BD%9CAI%E7%9F%AD%E7%89%87) — 800.7万
12. [从mj时代进入到rdj时代](https://www.douyin.com/search/%E4%BB%8Emj%E6%97%B6%E4%BB%A3%E8%BF%9B%E5%85%A5%E5%88%B0rdj%E6%97%B6%E4%BB%A3) — 785.4万
13. [青稚和不齐舞团就这样迈进2027](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E5%92%8C%E4%B8%8D%E9%BD%90%E8%88%9E%E5%9B%A2%E5%B0%B1%E8%BF%99%E6%A0%B7%E8%BF%88%E8%BF%9B2027) — 783.8万
14. [毁灭博士我们不怕你](https://www.douyin.com/search/%E6%AF%81%E7%81%AD%E5%8D%9A%E5%A3%AB%E6%88%91%E4%BB%AC%E4%B8%8D%E6%80%95%E4%BD%A0) — 781.6万
15. [特朗普：愿向中国出口更多芯片](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%EF%BC%9A%E6%84%BF%E5%90%91%E4%B8%AD%E5%9B%BD%E5%87%BA%E5%8F%A3%E6%9B%B4%E5%A4%9A%E8%8A%AF%E7%89%87) — 781万
16. [火影忍者手游自来也双形态爆料](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%BF%8D%E8%80%85%E6%89%8B%E6%B8%B8%E8%87%AA%E6%9D%A5%E4%B9%9F%E5%8F%8C%E5%BD%A2%E6%80%81%E7%88%86%E6%96%99) — 780.6万
17. [复仇者联盟5正式上映](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E6%AD%A3%E5%BC%8F%E4%B8%8A%E6%98%A0) — 779.1万
18. [此刻的生活大结局](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E5%A4%A7%E7%BB%93%E5%B1%80) — 778.7万
19. [2026国剧盛典](https://www.douyin.com/search/2026%E5%9B%BD%E5%89%A7%E7%9B%9B%E5%85%B8) — 777.4万
20. [爱到尽头覆水难收](https://www.douyin.com/search/%E7%88%B1%E5%88%B0%E5%B0%BD%E5%A4%B4%E8%A6%86%E6%B0%B4%E9%9A%BE%E6%94%B6) — 775.3万
21. [我的音准天赋藏不住了](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E9%9F%B3%E5%87%86%E5%A4%A9%E8%B5%8B%E8%97%8F%E4%B8%8D%E4%BD%8F%E4%BA%86) — 774.5万
22. [原神7.3版本必做事项](https://www.douyin.com/search/%E5%8E%9F%E7%A5%9E7.3%E7%89%88%E6%9C%AC%E5%BF%85%E5%81%9A%E4%BA%8B%E9%A1%B9) — 774.4万
23. [一口气看完复联5首场太爽了](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E7%9C%8B%E5%AE%8C%E5%A4%8D%E8%81%945%E9%A6%96%E5%9C%BA%E5%A4%AA%E7%88%BD%E4%BA%86) — 774.3万
24. [复联5首批影评新鲜出炉了](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E9%A6%96%E6%89%B9%E5%BD%B1%E8%AF%84%E6%96%B0%E9%B2%9C%E5%87%BA%E7%82%89%E4%BA%86) — 772.9万
25. [是时候在擂台上一决高下了](https://www.douyin.com/search/%E6%98%AF%E6%97%B6%E5%80%99%E5%9C%A8%E6%93%82%E5%8F%B0%E4%B8%8A%E4%B8%80%E5%86%B3%E9%AB%98%E4%B8%8B%E4%BA%86) — 772.6万
26. [复仇者联盟5口碑](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E5%8F%A3%E7%A2%91) — 772.3万
27. [复联5到底值不值得看](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E5%88%B0%E5%BA%95%E5%80%BC%E4%B8%8D%E5%80%BC%E5%BE%97%E7%9C%8B) — 772万
28. [新聊斋开播](https://www.douyin.com/search/%E6%96%B0%E8%81%8A%E6%96%8B%E5%BC%80%E6%92%AD) — 770.6万
29. [云初令19集彻底疯狂](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A419%E9%9B%86%E5%BD%BB%E5%BA%95%E7%96%AF%E7%8B%82) — 769.8万
30. [测你适合浓妆还是淡妆](https://www.douyin.com/search/%E6%B5%8B%E4%BD%A0%E9%80%82%E5%90%88%E6%B5%93%E5%A6%86%E8%BF%98%E6%98%AF%E6%B7%A1%E5%A6%86) — 769.7万
31. [复联5看完我先说](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E7%9C%8B%E5%AE%8C%E6%88%91%E5%85%88%E8%AF%B4) — 769.5万
32. [原神7.3满命冰神有多夸张](https://www.douyin.com/search/%E5%8E%9F%E7%A5%9E7.3%E6%BB%A1%E5%91%BD%E5%86%B0%E7%A5%9E%E6%9C%89%E5%A4%9A%E5%A4%B8%E5%BC%A0) — 769.2万
33. [江辰杀死了这个冬天](https://www.douyin.com/search/%E6%B1%9F%E8%BE%B0%E6%9D%80%E6%AD%BB%E4%BA%86%E8%BF%99%E4%B8%AA%E5%86%AC%E5%A4%A9) — 769.1万
34. [所有人进入大雨时代文王篇](https://www.douyin.com/search/%E6%89%80%E6%9C%89%E4%BA%BA%E8%BF%9B%E5%85%A5%E5%A4%A7%E9%9B%A8%E6%97%B6%E4%BB%A3%E6%96%87%E7%8E%8B%E7%AF%87) — 769万
35. [萌宝谈多情必多疑](https://www.douyin.com/search/%E8%90%8C%E5%AE%9D%E8%B0%88%E5%A4%9A%E6%83%85%E5%BF%85%E5%A4%9A%E7%96%91) — 768.3万
36. [甲亢哥二次打卡重庆](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E4%BA%8C%E6%AC%A1%E6%89%93%E5%8D%A1%E9%87%8D%E5%BA%86) — 768.1万
37. [猗窝座雪地术式展开](https://www.douyin.com/search/%E7%8C%97%E7%AA%9D%E5%BA%A7%E9%9B%AA%E5%9C%B0%E6%9C%AF%E5%BC%8F%E5%B1%95%E5%BC%80) — 767.7万
38. [点亮我的年度旅行足迹](https://www.douyin.com/search/%E7%82%B9%E4%BA%AE%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%97%85%E8%A1%8C%E8%B6%B3%E8%BF%B9) — 767.7万
39. [交换南京雪景神图](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E5%8D%97%E4%BA%AC%E9%9B%AA%E6%99%AF%E7%A5%9E%E5%9B%BE) — 767.1万
40. [弥补了无法坐滚筒洗衣机的遗憾](https://www.douyin.com/search/%E5%BC%A5%E8%A1%A5%E4%BA%86%E6%97%A0%E6%B3%95%E5%9D%90%E6%BB%9A%E7%AD%92%E6%B4%97%E8%A1%A3%E6%9C%BA%E7%9A%84%E9%81%97%E6%86%BE) — 767.1万
41. [青稚解锁新概念坐播比武大会](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E8%A7%A3%E9%94%81%E6%96%B0%E6%A6%82%E5%BF%B5%E5%9D%90%E6%92%AD%E6%AF%94%E6%AD%A6%E5%A4%A7%E4%BC%9A) — 766.7万
42. [交换武汉雪景神图](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E6%AD%A6%E6%B1%89%E9%9B%AA%E6%99%AF%E7%A5%9E%E5%9B%BE) — 766.1万
43. [奶茶界正式迎来超长时代](https://www.douyin.com/search/%E5%A5%B6%E8%8C%B6%E7%95%8C%E6%AD%A3%E5%BC%8F%E8%BF%8E%E6%9D%A5%E8%B6%85%E9%95%BF%E6%97%B6%E4%BB%A3) — 766.1万
44. [跨过2026迎接2027](https://www.douyin.com/search/%E8%B7%A8%E8%BF%872026%E8%BF%8E%E6%8E%A52027) — 765.9万
45. [南京梧桐大道的雪景封神了](https://www.douyin.com/search/%E5%8D%97%E4%BA%AC%E6%A2%A7%E6%A1%90%E5%A4%A7%E9%81%93%E7%9A%84%E9%9B%AA%E6%99%AF%E5%B0%81%E7%A5%9E%E4%BA%86) — 765.6万
46. [天南地北我在长白山追雪](https://www.douyin.com/search/%E5%A4%A9%E5%8D%97%E5%9C%B0%E5%8C%97%E6%88%91%E5%9C%A8%E9%95%BF%E7%99%BD%E5%B1%B1%E8%BF%BD%E9%9B%AA) — 765.2万
47. [武汉现实版雪国列车来了](https://www.douyin.com/search/%E6%AD%A6%E6%B1%89%E7%8E%B0%E5%AE%9E%E7%89%88%E9%9B%AA%E5%9B%BD%E5%88%97%E8%BD%A6%E6%9D%A5%E4%BA%86) — 765.1万
48. [有手就行亚裔可可妆](https://www.douyin.com/search/%E6%9C%89%E6%89%8B%E5%B0%B1%E8%A1%8C%E4%BA%9A%E8%A3%94%E5%8F%AF%E5%8F%AF%E5%A6%86) — 765.1万
49. [人类对于奶酪的开发不足1%](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E5%AF%B9%E4%BA%8E%E5%A5%B6%E9%85%AA%E7%9A%84%E5%BC%80%E5%8F%91%E4%B8%8D%E8%B6%B31%25) — 765万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-17.md)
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
