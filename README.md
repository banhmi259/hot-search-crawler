# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-11-29 04:36**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [户籍工作人员把刘招男改成刘照嫣](https://s.weibo.com/weibo?q=%E6%88%B7%E7%B1%8D%E5%B7%A5%E4%BD%9C%E4%BA%BA%E5%91%98%E6%8A%8A%E5%88%98%E6%8B%9B%E7%94%B7%E6%94%B9%E6%88%90%E5%88%98%E7%85%A7%E5%AB%A3) — 16.9万 · 热
2. [曼联0比4布伦特福德](https://s.weibo.com/weibo?q=%E6%9B%BC%E8%81%940%E6%AF%944%E5%B8%83%E4%BC%A6%E7%89%B9%E7%A6%8F%E5%BE%B7) — 9.7万
3. [冰雪旅游全域升温燃动冬日文旅](https://s.weibo.com/weibo?q=%23%E5%86%B0%E9%9B%AA%E6%97%85%E6%B8%B8%E5%85%A8%E5%9F%9F%E5%8D%87%E6%B8%A9%E7%87%83%E5%8A%A8%E5%86%AC%E6%97%A5%E6%96%87%E6%97%85%23) — 7.3万
4. [霍启山娜然宣布恋情](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E5%AE%A3%E5%B8%83%E6%81%8B%E6%83%85%23) — 6.9万 · 热
5. [厉娜察觉被点煤气灯](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C%E5%AF%9F%E8%A7%89%E8%A2%AB%E7%82%B9%E7%85%A4%E6%B0%94%E7%81%AF) — 6.7万 · 热
6. [曝寡姐美队卷入私密录像风波](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%AF%A1%E5%A7%90%E7%BE%8E%E9%98%9F%E5%8D%B7%E5%85%A5%E7%A7%81%E5%AF%86%E5%BD%95%E5%83%8F%E9%A3%8E%E6%B3%A2%23) — 6.5万 · 热
7. [女生回应酒吧蹦迪偶遇于东来](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E7%94%9F%E5%9B%9E%E5%BA%94%E9%85%92%E5%90%A7%E8%B9%A6%E8%BF%AA%E5%81%B6%E9%81%87%E4%BA%8E%E4%B8%9C%E6%9D%A5%23) — 6.2万
8. [难怪都说霍家三兄弟三段婚事](https://s.weibo.com/weibo?q=%23%E9%9A%BE%E6%80%AA%E9%83%BD%E8%AF%B4%E9%9C%8D%E5%AE%B6%E4%B8%89%E5%85%84%E5%BC%9F%E4%B8%89%E6%AE%B5%E5%A9%9A%E4%BA%8B%23) — 4.6万
9. [宇树机器人杀进美国达人秀总决赛](https://s.weibo.com/weibo?q=%23%E5%AE%87%E6%A0%91%E6%9C%BA%E5%99%A8%E4%BA%BA%E6%9D%80%E8%BF%9B%E7%BE%8E%E5%9B%BD%E8%BE%BE%E4%BA%BA%E7%A7%80%E6%80%BB%E5%86%B3%E8%B5%9B%23) — 4.5万
10. [曼联10轮不胜](https://s.weibo.com/weibo?q=%23%E6%9B%BC%E8%81%9410%E8%BD%AE%E4%B8%8D%E8%83%9C%23) — 4.5万
11. [曝柳岩取关厉娜](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%9F%B3%E5%B2%A9%E5%8F%96%E5%85%B3%E5%8E%89%E5%A8%9C%23) — 4.4万 · 热
12. [司机送还遗失手机收100元乘客报警](https://s.weibo.com/weibo?q=%23%E5%8F%B8%E6%9C%BA%E9%80%81%E8%BF%98%E9%81%97%E5%A4%B1%E6%89%8B%E6%9C%BA%E6%94%B6100%E5%85%83%E4%B9%98%E5%AE%A2%E6%8A%A5%E8%AD%A6%23) — 4.4万 · 热
13. [易烊千玺回复了王俊凯王源](https://s.weibo.com/weibo?q=%23%E6%98%93%E7%83%8A%E5%8D%83%E7%8E%BA%E5%9B%9E%E5%A4%8D%E4%BA%86%E7%8E%8B%E4%BF%8A%E5%87%AF%E7%8E%8B%E6%BA%90%23) — 4.3万 · 热
14. [霍家三个儿媳三种国籍](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%AE%B6%E4%B8%89%E4%B8%AA%E5%84%BF%E5%AA%B3%E4%B8%89%E7%A7%8D%E5%9B%BD%E7%B1%8D%23) — 4.2万
15. [白小纯只记得沙特道歉的原因](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%8F%AA%E8%AE%B0%E5%BE%97%E6%B2%99%E7%89%B9%E9%81%93%E6%AD%89%E7%9A%84%E5%8E%9F%E5%9B%A0%23) — 4.2万
16. [王安宇王楚然抽象开团秒跟](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AE%89%E5%AE%87%E7%8E%8B%E6%A5%9A%E7%84%B6%E6%8A%BD%E8%B1%A1%E5%BC%80%E5%9B%A2%E7%A7%92%E8%B7%9F%23) — 4.2万 · 综艺
17. [为什么很少看到青海IP](https://s.weibo.com/weibo?q=%E4%B8%BA%E4%BB%80%E4%B9%88%E5%BE%88%E5%B0%91%E7%9C%8B%E5%88%B0%E9%9D%92%E6%B5%B7IP) — 3.8万
18. [张泉灵评论区被质问哭什么](https://s.weibo.com/weibo?q=%E5%BC%A0%E6%B3%89%E7%81%B5%E8%AF%84%E8%AE%BA%E5%8C%BA%E8%A2%AB%E8%B4%A8%E9%97%AE%E5%93%AD%E4%BB%80%E4%B9%88) — 3.7万
19. [两京十五日史冠](https://s.weibo.com/weibo?q=%23%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E5%8F%B2%E5%86%A0%23) — 3.7万 · 剧集
20. [女子将40万黄金放车顶开一路忘拿](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E5%B0%8640%E4%B8%87%E9%BB%84%E9%87%91%E6%94%BE%E8%BD%A6%E9%A1%B6%E5%BC%80%E4%B8%80%E8%B7%AF%E5%BF%98%E6%8B%BF%23) — 3.7万
21. [我从未如此佩服豆包](https://s.weibo.com/weibo?q=%E6%88%91%E4%BB%8E%E6%9C%AA%E5%A6%82%E6%AD%A4%E4%BD%A9%E6%9C%8D%E8%B1%86%E5%8C%85) — 3.7万
22. [真想和好不会让全网当判官](https://s.weibo.com/weibo?q=%E7%9C%9F%E6%83%B3%E5%92%8C%E5%A5%BD%E4%B8%8D%E4%BC%9A%E8%AE%A9%E5%85%A8%E7%BD%91%E5%BD%93%E5%88%A4%E5%AE%98) — 3.7万
23. [建议低谷期的人多逛市中心的商场](https://s.weibo.com/weibo?q=%E5%BB%BA%E8%AE%AE%E4%BD%8E%E8%B0%B7%E6%9C%9F%E7%9A%84%E4%BA%BA%E5%A4%9A%E9%80%9B%E5%B8%82%E4%B8%AD%E5%BF%83%E7%9A%84%E5%95%86%E5%9C%BA) — 3.7万
24. [伞兵录完后会友期直播嗓子哑了](https://s.weibo.com/weibo?q=%23%E4%BC%9E%E5%85%B5%E5%BD%95%E5%AE%8C%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E7%9B%B4%E6%92%AD%E5%97%93%E5%AD%90%E5%93%91%E4%BA%86%23) — 3.7万
25. [李思潼获金狮大赏影后](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E6%80%9D%E6%BD%BC%E8%8E%B7%E9%87%91%E7%8B%AE%E5%A4%A7%E8%B5%8F%E5%BD%B1%E5%90%8E%23) — 3.7万 · 电影
26. [娜然合照中与霍母亲密牵手](https://s.weibo.com/weibo?q=%23%E5%A8%9C%E7%84%B6%E5%90%88%E7%85%A7%E4%B8%AD%E4%B8%8E%E9%9C%8D%E6%AF%8D%E4%BA%B2%E5%AF%86%E7%89%B5%E6%89%8B%23) — 3.3万
27. [白小纯长得帅就算唱歌也这么算了](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E9%95%BF%E5%BE%97%E5%B8%85%E5%B0%B1%E7%AE%97%E5%94%B1%E6%AD%8C%E4%B9%9F%E8%BF%99%E4%B9%88%E7%AE%97%E4%BA%86%23) — 3.1万
28. [两京十五日热播带火南京文旅](https://s.weibo.com/weibo?q=%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E7%83%AD%E6%92%AD%E5%B8%A6%E7%81%AB%E5%8D%97%E4%BA%AC%E6%96%87%E6%97%85) — 3.1万
29. [最强厄尔尼诺将影响我国今冬明春](https://s.weibo.com/weibo?q=%23%E6%9C%80%E5%BC%BA%E5%8E%84%E5%B0%94%E5%B0%BC%E8%AF%BA%E5%B0%86%E5%BD%B1%E5%93%8D%E6%88%91%E5%9B%BD%E4%BB%8A%E5%86%AC%E6%98%8E%E6%98%A5%23) — 3.1万
30. [美媒卧底中国电子市场闹大笑话](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E5%AA%92%E5%8D%A7%E5%BA%95%E4%B8%AD%E5%9B%BD%E7%94%B5%E5%AD%90%E5%B8%82%E5%9C%BA%E9%97%B9%E5%A4%A7%E7%AC%91%E8%AF%9D%23) — 3.1万
31. [证监会严肃查处南京路宝宝总](https://s.weibo.com/weibo?q=%23%E8%AF%81%E7%9B%91%E4%BC%9A%E4%B8%A5%E8%82%83%E6%9F%A5%E5%A4%84%E5%8D%97%E4%BA%AC%E8%B7%AF%E5%AE%9D%E5%AE%9D%E6%80%BB%23) — 3.1万
32. [青稚打完比赛回来家变天了](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E6%89%93%E5%AE%8C%E6%AF%94%E8%B5%9B%E5%9B%9E%E6%9D%A5%E5%AE%B6%E5%8F%98%E5%A4%A9%E4%BA%86%23) — 3.1万 · 新
33. [韩网热议BLG新AD](https://s.weibo.com/weibo?q=%23%E9%9F%A9%E7%BD%91%E7%83%AD%E8%AE%AEBLG%E6%96%B0AD%23) — 3.1万
34. [家长熬夜刷手机孩子迟到](https://s.weibo.com/weibo?q=%E5%AE%B6%E9%95%BF%E7%86%AC%E5%A4%9C%E5%88%B7%E6%89%8B%E6%9C%BA%E5%AD%A9%E5%AD%90%E8%BF%9F%E5%88%B0) — 3.1万
35. [两京十五日对比大明王朝1566](https://s.weibo.com/weibo?q=%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E5%AF%B9%E6%AF%94%E5%A4%A7%E6%98%8E%E7%8E%8B%E6%9C%9D1566) — 3.1万
36. [曼联vs布伦特福德](https://s.weibo.com/weibo?q=%E6%9B%BC%E8%81%94vs%E5%B8%83%E4%BC%A6%E7%89%B9%E7%A6%8F%E5%BE%B7) — 3.1万
37. [戚薇和李承铉真的好有前瞻性](https://s.weibo.com/weibo?q=%23%E6%88%9A%E8%96%87%E5%92%8C%E6%9D%8E%E6%89%BF%E9%93%89%E7%9C%9F%E7%9A%84%E5%A5%BD%E6%9C%89%E5%89%8D%E7%9E%BB%E6%80%A7%23) — 3.1万
38. [许飞20周年演唱会](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E20%E5%91%A8%E5%B9%B4%E6%BC%94%E5%94%B1%E4%BC%9A) — 3.1万 · 演出
39. [蔡徐坤唱了张国荣的我](https://s.weibo.com/weibo?q=%E8%94%A1%E5%BE%90%E5%9D%A4%E5%94%B1%E4%BA%86%E5%BC%A0%E5%9B%BD%E8%8D%A3%E7%9A%84%E6%88%91) — 3.1万 · 演出
40. [金狮大赏获奖名单](https://s.weibo.com/weibo?q=%23%E9%87%91%E7%8B%AE%E5%A4%A7%E8%B5%8F%E8%8E%B7%E5%A5%96%E5%90%8D%E5%8D%95%23) — 3.1万
41. [温瑞博世青赛4冠王](https://s.weibo.com/weibo?q=%23%E6%B8%A9%E7%91%9E%E5%8D%9A%E4%B8%96%E9%9D%92%E8%B5%9B4%E5%86%A0%E7%8E%8B%23) — 3.1万
42. [结婚千万不能找同村的](https://s.weibo.com/weibo?q=%E7%BB%93%E5%A9%9A%E5%8D%83%E4%B8%87%E4%B8%8D%E8%83%BD%E6%89%BE%E5%90%8C%E6%9D%91%E7%9A%84) — 3.1万
43. [妈妈上厕所用玩具把孩子铐围栏上](https://s.weibo.com/weibo?q=%23%E5%A6%88%E5%A6%88%E4%B8%8A%E5%8E%95%E6%89%80%E7%94%A8%E7%8E%A9%E5%85%B7%E6%8A%8A%E5%AD%A9%E5%AD%90%E9%93%90%E5%9B%B4%E6%A0%8F%E4%B8%8A%23) — 3.1万
44. [三亚选对地方不会被宰](https://s.weibo.com/weibo?q=%E4%B8%89%E4%BA%9A%E9%80%89%E5%AF%B9%E5%9C%B0%E6%96%B9%E4%B8%8D%E4%BC%9A%E8%A2%AB%E5%AE%B0) — 3.1万
45. [歌手鹿晗](https://s.weibo.com/weibo?q=%E6%AD%8C%E6%89%8B%E9%B9%BF%E6%99%97) — 3.1万 · 演出
46. [伞兵说不会ob自己](https://s.weibo.com/weibo?q=%23%E4%BC%9E%E5%85%B5%E8%AF%B4%E4%B8%8D%E4%BC%9Aob%E8%87%AA%E5%B7%B1%23) — 3.1万
47. [巴基斯坦总理天地通话秀中文](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E5%9F%BA%E6%96%AF%E5%9D%A6%E6%80%BB%E7%90%86%E5%A4%A9%E5%9C%B0%E9%80%9A%E8%AF%9D%E7%A7%80%E4%B8%AD%E6%96%87%23) — 3.1万
48. [上海高架3车碰撞肇事车撞飞](https://s.weibo.com/weibo?q=%23%E4%B8%8A%E6%B5%B7%E9%AB%98%E6%9E%B63%E8%BD%A6%E7%A2%B0%E6%92%9E%E8%82%87%E4%BA%8B%E8%BD%A6%E6%92%9E%E9%A3%9E%23) — 3.1万
49. [董明珠称骂人并无恶意](https://s.weibo.com/weibo?q=%23%E8%91%A3%E6%98%8E%E7%8F%A0%E7%A7%B0%E9%AA%82%E4%BA%BA%E5%B9%B6%E6%97%A0%E6%81%B6%E6%84%8F%23) — 3.1万
50. [吴世勋晒与周冬雨合照](https://s.weibo.com/weibo?q=%23%E5%90%B4%E4%B8%96%E5%8B%8B%E6%99%92%E4%B8%8E%E5%91%A8%E5%86%AC%E9%9B%A8%E5%90%88%E7%85%A7%23) — 3.1万 · 演出

### 抖音

1. [俄乌两军冬季战前补给成重中之重](https://www.douyin.com/search/%E4%BF%84%E4%B9%8C%E4%B8%A4%E5%86%9B%E5%86%AC%E5%AD%A3%E6%88%98%E5%89%8D%E8%A1%A5%E7%BB%99%E6%88%90%E9%87%8D%E4%B8%AD%E4%B9%8B%E9%87%8D) — 1130.9万
2. [U17国足将迎战塞尔维亚](https://www.douyin.com/search/U17%E5%9B%BD%E8%B6%B3%E5%B0%86%E8%BF%8E%E6%88%98%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A) — 1101.2万
3. [神23和神24航天员完成在轨交接](https://www.douyin.com/search/%E7%A5%9E23%E5%92%8C%E7%A5%9E24%E8%88%AA%E5%A4%A9%E5%91%98%E5%AE%8C%E6%88%90%E5%9C%A8%E8%BD%A8%E4%BA%A4%E6%8E%A5) — 1080.4万
4. [淡人穿出时髦感的冬季穿搭](https://www.douyin.com/search/%E6%B7%A1%E4%BA%BA%E7%A9%BF%E5%87%BA%E6%97%B6%E9%AB%A6%E6%84%9F%E7%9A%84%E5%86%AC%E5%AD%A3%E7%A9%BF%E6%90%AD) — 1079.9万
5. [坐火车的正确打开方式](https://www.douyin.com/search/%E5%9D%90%E7%81%AB%E8%BD%A6%E7%9A%84%E6%AD%A3%E7%A1%AE%E6%89%93%E5%BC%80%E6%96%B9%E5%BC%8F) — 1018万
6. [立陶宛高层两天内对台三次发声](https://www.douyin.com/search/%E7%AB%8B%E9%99%B6%E5%AE%9B%E9%AB%98%E5%B1%82%E4%B8%A4%E5%A4%A9%E5%86%85%E5%AF%B9%E5%8F%B0%E4%B8%89%E6%AC%A1%E5%8F%91%E5%A3%B0) — 1008.3万
7. [拿破仑夹克轻松拿捏秋冬混搭风](https://www.douyin.com/search/%E6%8B%BF%E7%A0%B4%E4%BB%91%E5%A4%B9%E5%85%8B%E8%BD%BB%E6%9D%BE%E6%8B%BF%E6%8D%8F%E7%A7%8B%E5%86%AC%E6%B7%B7%E6%90%AD%E9%A3%8E) — 876.4万
8. [冬天来一口榴莲炒冰夯爆了](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E6%9D%A5%E4%B8%80%E5%8F%A3%E6%A6%B4%E8%8E%B2%E7%82%92%E5%86%B0%E5%A4%AF%E7%88%86%E4%BA%86) — 871.2万
9. [冬装和冷空气一起到货了](https://www.douyin.com/search/%E5%86%AC%E8%A3%85%E5%92%8C%E5%86%B7%E7%A9%BA%E6%B0%94%E4%B8%80%E8%B5%B7%E5%88%B0%E8%B4%A7%E4%BA%86) — 868.7万
10. [巴方官员同巴基斯坦航天员通话](https://www.douyin.com/search/%E5%B7%B4%E6%96%B9%E5%AE%98%E5%91%98%E5%90%8C%E5%B7%B4%E5%9F%BA%E6%96%AF%E5%9D%A6%E8%88%AA%E5%A4%A9%E5%91%98%E9%80%9A%E8%AF%9D) — 854.3万
11. [余秀华现身许飞杭州演唱会](https://www.douyin.com/search/%E4%BD%99%E7%A7%80%E5%8D%8E%E7%8E%B0%E8%BA%AB%E8%AE%B8%E9%A3%9E%E6%9D%AD%E5%B7%9E%E6%BC%94%E5%94%B1%E4%BC%9A) — 848.2万
12. [边伯贤澳门见面会唱了女孩](https://www.douyin.com/search/%E8%BE%B9%E4%BC%AF%E8%B4%A4%E6%BE%B3%E9%97%A8%E8%A7%81%E9%9D%A2%E4%BC%9A%E5%94%B1%E4%BA%86%E5%A5%B3%E5%AD%A9) — 831.5万
13. [绵竹辟谣“多次违停也要去烤肉店”](https://www.douyin.com/search/%E7%BB%B5%E7%AB%B9%E8%BE%9F%E8%B0%A3%E2%80%9C%E5%A4%9A%E6%AC%A1%E8%BF%9D%E5%81%9C%E4%B9%9F%E8%A6%81%E5%8E%BB%E7%83%A4%E8%82%89%E5%BA%97%E2%80%9D) — 822.6万
14. [3名航天员将携神秘礼物返回地球](https://www.douyin.com/search/3%E5%90%8D%E8%88%AA%E5%A4%A9%E5%91%98%E5%B0%86%E6%90%BA%E7%A5%9E%E7%A7%98%E7%A4%BC%E7%89%A9%E8%BF%94%E5%9B%9E%E5%9C%B0%E7%90%83) — 796.4万
15. [歼35A首次近距离展示](https://www.douyin.com/search/%E6%AD%BC35A%E9%A6%96%E6%AC%A1%E8%BF%91%E8%B7%9D%E7%A6%BB%E5%B1%95%E7%A4%BA) — 782.3万
16. [独牙200万柯秉中夺冠](https://www.douyin.com/search/%E7%8B%AC%E7%89%99200%E4%B8%87%E6%9F%AF%E7%A7%89%E4%B8%AD%E5%A4%BA%E5%86%A0) — 782.1万
17. [黄霄雲厦门演唱会](https://www.douyin.com/search/%E9%BB%84%E9%9C%84%E9%9B%B2%E5%8E%A6%E9%97%A8%E6%BC%94%E5%94%B1%E4%BC%9A) — 781.8万
18. [中国女足3:0战胜泰国](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E5%A5%B3%E8%B6%B33:0%E6%88%98%E8%83%9C%E6%B3%B0%E5%9B%BD) — 781.2万
19. [我担的KissMySoul甜到我心里了](https://www.douyin.com/search/%E6%88%91%E6%8B%85%E7%9A%84KissMySoul%E7%94%9C%E5%88%B0%E6%88%91%E5%BF%83%E9%87%8C%E4%BA%86) — 779.2万
20. [用小火人的方式打开甄嬛传](https://www.douyin.com/search/%E7%94%A8%E5%B0%8F%E7%81%AB%E4%BA%BA%E7%9A%84%E6%96%B9%E5%BC%8F%E6%89%93%E5%BC%80%E7%94%84%E5%AC%9B%E4%BC%A0) — 778.3万
21. [2026年成都混团抽签结果](https://www.douyin.com/search/2026%E5%B9%B4%E6%88%90%E9%83%BD%E6%B7%B7%E5%9B%A2%E6%8A%BD%E7%AD%BE%E7%BB%93%E6%9E%9C) — 777.6万
22. [王嘉尔重庆演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E9%87%8D%E5%BA%86%E6%BC%94%E5%94%B1%E4%BC%9A) — 777.3万
23. [种粮农民为啥感谢李少昆](https://www.douyin.com/search/%E7%A7%8D%E7%B2%AE%E5%86%9C%E6%B0%91%E4%B8%BA%E5%95%A5%E6%84%9F%E8%B0%A2%E6%9D%8E%E5%B0%91%E6%98%86) — 777.1万
24. [阿图什杯半决赛](https://www.douyin.com/search/%E9%98%BF%E5%9B%BE%E4%BB%80%E6%9D%AF%E5%8D%8A%E5%86%B3%E8%B5%9B) — 775.5万
25. [萌宠的星期六是灰色的](https://www.douyin.com/search/%E8%90%8C%E5%AE%A0%E7%9A%84%E6%98%9F%E6%9C%9F%E5%85%AD%E6%98%AF%E7%81%B0%E8%89%B2%E7%9A%84) — 773.4万
26. [文班亚马暴扣大帽统治攻防](https://www.douyin.com/search/%E6%96%87%E7%8F%AD%E4%BA%9A%E9%A9%AC%E6%9A%B4%E6%89%A3%E5%A4%A7%E5%B8%BD%E7%BB%9F%E6%B2%BB%E6%94%BB%E9%98%B2) — 773.3万
27. [邓超Angelababy空降阿可千猫王国](https://www.douyin.com/search/%E9%82%93%E8%B6%85Angelababy%E7%A9%BA%E9%99%8D%E9%98%BF%E5%8F%AF%E5%8D%83%E7%8C%AB%E7%8E%8B%E5%9B%BD) — 772.7万
28. [不为人知的故事情感浓度超高](https://www.douyin.com/search/%E4%B8%8D%E4%B8%BA%E4%BA%BA%E7%9F%A5%E7%9A%84%E6%95%85%E4%BA%8B%E6%83%85%E6%84%9F%E6%B5%93%E5%BA%A6%E8%B6%85%E9%AB%98) — 772.4万
29. [现在就出发全员大方展示太养眼](https://www.douyin.com/search/%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%91%E5%85%A8%E5%91%98%E5%A4%A7%E6%96%B9%E5%B1%95%E7%A4%BA%E5%A4%AA%E5%85%BB%E7%9C%BC) — 772.1万
30. [秋冬通勤气质穿搭教程](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E9%80%9A%E5%8B%A4%E6%B0%94%E8%B4%A8%E7%A9%BF%E6%90%AD%E6%95%99%E7%A8%8B) — 771.5万
31. [星期六是有田曦薇的颜色](https://www.douyin.com/search/%E6%98%9F%E6%9C%9F%E5%85%AD%E6%98%AF%E6%9C%89%E7%94%B0%E6%9B%A6%E8%96%87%E7%9A%84%E9%A2%9C%E8%89%B2) — 771.1万
32. [马刺逆转湖人](https://www.douyin.com/search/%E9%A9%AC%E5%88%BA%E9%80%86%E8%BD%AC%E6%B9%96%E4%BA%BA) — 771万
33. [熊出没之探险日记开播9周年](https://www.douyin.com/search/%E7%86%8A%E5%87%BA%E6%B2%A1%E4%B9%8B%E6%8E%A2%E9%99%A9%E6%97%A5%E8%AE%B0%E5%BC%80%E6%92%AD9%E5%91%A8%E5%B9%B4) — 770.5万
34. [张杰武汉演唱会](https://www.douyin.com/search/%E5%BC%A0%E6%9D%B0%E6%AD%A6%E6%B1%89%E6%BC%94%E5%94%B1%E4%BC%9A) — 770.3万
35. [第五人格出版编辑精华PV公开](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E5%87%BA%E7%89%88%E7%BC%96%E8%BE%91%E7%B2%BE%E5%8D%8EPV%E5%85%AC%E5%BC%80) — 770.1万
36. [我就这样暴力长开](https://www.douyin.com/search/%E6%88%91%E5%B0%B1%E8%BF%99%E6%A0%B7%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80) — 769.7万
37. [76人大胜步行者晋级淘汰赛](https://www.douyin.com/search/76%E4%BA%BA%E5%A4%A7%E8%83%9C%E6%AD%A5%E8%A1%8C%E8%80%85%E6%99%8B%E7%BA%A7%E6%B7%98%E6%B1%B0%E8%B5%9B) — 769.5万
38. [蛋仔暖冬福利来袭](https://www.douyin.com/search/%E8%9B%8B%E4%BB%94%E6%9A%96%E5%86%AC%E7%A6%8F%E5%88%A9%E6%9D%A5%E8%A2%AD) — 769.1万
39. [金宝珠谢砚海龟汤表白好甜](https://www.douyin.com/search/%E9%87%91%E5%AE%9D%E7%8F%A0%E8%B0%A2%E7%A0%9A%E6%B5%B7%E9%BE%9F%E6%B1%A4%E8%A1%A8%E7%99%BD%E5%A5%BD%E7%94%9C) — 768.5万
40. [coke赔小朋友自行车](https://www.douyin.com/search/coke%E8%B5%94%E5%B0%8F%E6%9C%8B%E5%8F%8B%E8%87%AA%E8%A1%8C%E8%BD%A6) — 767.8万
41. [你看世间朗朗有光照](https://www.douyin.com/search/%E4%BD%A0%E7%9C%8B%E4%B8%96%E9%97%B4%E6%9C%97%E6%9C%97%E6%9C%89%E5%85%89%E7%85%A7) — 767.7万
42. [二档大姨模仿申请出战](https://www.douyin.com/search/%E4%BA%8C%E6%A1%A3%E5%A4%A7%E5%A7%A8%E6%A8%A1%E4%BB%BF%E7%94%B3%E8%AF%B7%E5%87%BA%E6%88%98) — 767.4万
43. [看海BO3挑战](https://www.douyin.com/search/%E7%9C%8B%E6%B5%B7BO3%E6%8C%91%E6%88%98) — 767.3万
44. [就这样线下查无此人](https://www.douyin.com/search/%E5%B0%B1%E8%BF%99%E6%A0%B7%E7%BA%BF%E4%B8%8B%E6%9F%A5%E6%97%A0%E6%AD%A4%E4%BA%BA) — 767.1万
45. [盘点那些第五人格神操作](https://www.douyin.com/search/%E7%9B%98%E7%82%B9%E9%82%A3%E4%BA%9B%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E7%A5%9E%E6%93%8D%E4%BD%9C) — 766.6万
46. [看看前世的自己](https://www.douyin.com/search/%E7%9C%8B%E7%9C%8B%E5%89%8D%E4%B8%96%E7%9A%84%E8%87%AA%E5%B7%B1) — 766.4万
47. [严苛的训练迎来了专业选手](https://www.douyin.com/search/%E4%B8%A5%E8%8B%9B%E7%9A%84%E8%AE%AD%E7%BB%83%E8%BF%8E%E6%9D%A5%E4%BA%86%E4%B8%93%E4%B8%9A%E9%80%89%E6%89%8B) — 766.4万
48. [万妖图录传之云州异客登陆影院](https://www.douyin.com/search/%E4%B8%87%E5%A6%96%E5%9B%BE%E5%BD%95%E4%BC%A0%E4%B9%8B%E4%BA%91%E5%B7%9E%E5%BC%82%E5%AE%A2%E7%99%BB%E9%99%86%E5%BD%B1%E9%99%A2) — 766万
49. [摊牌了 我真有点实力](https://www.douyin.com/search/%E6%91%8A%E7%89%8C%E4%BA%86%20%E6%88%91%E7%9C%9F%E6%9C%89%E7%82%B9%E5%AE%9E%E5%8A%9B) — 766万
50. [绝区零FES](https://www.douyin.com/search/%E7%BB%9D%E5%8C%BA%E9%9B%B6FES) — 764.8万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-11-29.md)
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
