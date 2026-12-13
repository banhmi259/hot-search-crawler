# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-13 08:34**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [国家公祭日](https://s.weibo.com/weibo?q=%E5%9B%BD%E5%AE%B6%E5%85%AC%E7%A5%AD%E6%97%A5) — 106万 · 新
2. [抖音年度](https://s.weibo.com/weibo?q=%E6%8A%96%E9%9F%B3%E5%B9%B4%E5%BA%A6) — 75.7万 · 新
3. [专家解读中央经济工作会议](https://s.weibo.com/weibo?q=%23%E4%B8%93%E5%AE%B6%E8%A7%A3%E8%AF%BB%E4%B8%AD%E5%A4%AE%E7%BB%8F%E6%B5%8E%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%23) — 59.4万
4. [南京大屠杀](https://s.weibo.com/weibo?q=%E5%8D%97%E4%BA%AC%E5%A4%A7%E5%B1%A0%E6%9D%80) — 31.2万 · 新
5. [十年真爆剧没有现偶](https://s.weibo.com/weibo?q=%23%E5%8D%81%E5%B9%B4%E7%9C%9F%E7%88%86%E5%89%A7%E6%B2%A1%E6%9C%89%E7%8E%B0%E5%81%B6%23) — 31.1万 · 剧集
6. [坐飞机带充电宝要求再升级](https://s.weibo.com/weibo?q=%23%E5%9D%90%E9%A3%9E%E6%9C%BA%E5%B8%A6%E5%85%85%E7%94%B5%E5%AE%9D%E8%A6%81%E6%B1%82%E5%86%8D%E5%8D%87%E7%BA%A7%23) — 20.3万
7. [发现大家入冬后的保暖思路好清晰](https://s.weibo.com/weibo?q=%E5%8F%91%E7%8E%B0%E5%A4%A7%E5%AE%B6%E5%85%A5%E5%86%AC%E5%90%8E%E7%9A%84%E4%BF%9D%E6%9A%96%E6%80%9D%E8%B7%AF%E5%A5%BD%E6%B8%85%E6%99%B0) — 17.5万
8. [韩剧一到冬天就神剧不断](https://s.weibo.com/weibo?q=%23%E9%9F%A9%E5%89%A7%E4%B8%80%E5%88%B0%E5%86%AC%E5%A4%A9%E5%B0%B1%E7%A5%9E%E5%89%A7%E4%B8%8D%E6%96%AD%23) — 16.5万 · 新
9. [充电宝 新国标](https://s.weibo.com/weibo?q=%E5%85%85%E7%94%B5%E5%AE%9D+%E6%96%B0%E5%9B%BD%E6%A0%87) — 12.5万
10. [曼城3比3切尔西](https://s.weibo.com/weibo?q=%E6%9B%BC%E5%9F%8E3%E6%AF%943%E5%88%87%E5%B0%94%E8%A5%BF) — 12.2万 · 新
11. [霍启山娜然接吻霍启刚郭晶晶表情](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E6%8E%A5%E5%90%BB%E9%9C%8D%E5%90%AF%E5%88%9A%E9%83%AD%E6%99%B6%E6%99%B6%E8%A1%A8%E6%83%85%23) — 12.1万 · 热
12. [杨颖一块手表500万](https://s.weibo.com/weibo?q=%23%E6%9D%A8%E9%A2%96%E4%B8%80%E5%9D%97%E6%89%8B%E8%A1%A8500%E4%B8%87%23) — 12万 · 热
13. [77年杭州建工全员终止劳动合同](https://s.weibo.com/weibo?q=77%E5%B9%B4%E6%9D%AD%E5%B7%9E%E5%BB%BA%E5%B7%A5%E5%85%A8%E5%91%98%E7%BB%88%E6%AD%A2%E5%8A%B3%E5%8A%A8%E5%90%88%E5%90%8C) — 12万 · 新
14. [耿同学举报深大医学院院长造假](https://s.weibo.com/weibo?q=%E8%80%BF%E5%90%8C%E5%AD%A6%E4%B8%BE%E6%8A%A5%E6%B7%B1%E5%A4%A7%E5%8C%BB%E5%AD%A6%E9%99%A2%E9%99%A2%E9%95%BF%E9%80%A0%E5%81%87) — 11.9万 · 新
15. [何猷君妈妈现身霍启山娜然婚礼](https://s.weibo.com/weibo?q=%23%E4%BD%95%E7%8C%B7%E5%90%9B%E5%A6%88%E5%A6%88%E7%8E%B0%E8%BA%AB%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E5%A9%9A%E7%A4%BC%23) — 11.8万 · 新
16. [霍启山娜然听到霍启刚催生的反应](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A8%9C%E7%84%B6%E5%90%AC%E5%88%B0%E9%9C%8D%E5%90%AF%E5%88%9A%E5%82%AC%E7%94%9F%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 11.8万 · 新
17. [霍家三个不同国籍的儿媳同框](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%AE%B6%E4%B8%89%E4%B8%AA%E4%B8%8D%E5%90%8C%E5%9B%BD%E7%B1%8D%E7%9A%84%E5%84%BF%E5%AA%B3%E5%90%8C%E6%A1%86%23) — 11.7万 · 热
18. [小米SU7被指智驾实线变道撞货车](https://s.weibo.com/weibo?q=%E5%B0%8F%E7%B1%B3SU7%E8%A2%AB%E6%8C%87%E6%99%BA%E9%A9%BE%E5%AE%9E%E7%BA%BF%E5%8F%98%E9%81%93%E6%92%9E%E8%B4%A7%E8%BD%A6) — 11.6万 · 新
19. [塞尔维亚爆炸已超1000人受伤](https://s.weibo.com/weibo?q=%23%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E7%88%86%E7%82%B8%E5%B7%B2%E8%B6%851000%E4%BA%BA%E5%8F%97%E4%BC%A4%23) — 11.5万
20. [王嘉尔演唱会取消](https://s.weibo.com/weibo?q=%E7%8E%8B%E5%98%89%E5%B0%94%E6%BC%94%E5%94%B1%E4%BC%9A%E5%8F%96%E6%B6%88) — 11.5万 · 演出
21. [花两万买衣服后悔多年突然和解了](https://s.weibo.com/weibo?q=%E8%8A%B1%E4%B8%A4%E4%B8%87%E4%B9%B0%E8%A1%A3%E6%9C%8D%E5%90%8E%E6%82%94%E5%A4%9A%E5%B9%B4%E7%AA%81%E7%84%B6%E5%92%8C%E8%A7%A3%E4%BA%86) — 11.3万
22. [谁把孩子生在巅峰](https://s.weibo.com/weibo?q=%23%E8%B0%81%E6%8A%8A%E5%AD%A9%E5%AD%90%E7%94%9F%E5%9C%A8%E5%B7%85%E5%B3%B0%23) — 11.3万 · 新
23. [王一博排位赛破个人纪录](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E4%B8%80%E5%8D%9A%E6%8E%92%E4%BD%8D%E8%B5%9B%E7%A0%B4%E4%B8%AA%E4%BA%BA%E7%BA%AA%E5%BD%95%23) — 11.2万
24. [王楚钦孙颖莎颁奖笑料不断](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E9%92%A6%E5%AD%99%E9%A2%96%E8%8E%8E%E9%A2%81%E5%A5%96%E7%AC%91%E6%96%99%E4%B8%8D%E6%96%AD%23) — 11.2万
25. [以国之名祭奠30万遇难同胞](https://s.weibo.com/weibo?q=%E4%BB%A5%E5%9B%BD%E4%B9%8B%E5%90%8D%E7%A5%AD%E5%A5%A030%E4%B8%87%E9%81%87%E9%9A%BE%E5%90%8C%E8%83%9E) — 11.1万 · 新
26. [田曦薇最被低估的一部剧](https://s.weibo.com/weibo?q=%23%E7%94%B0%E6%9B%A6%E8%96%87%E6%9C%80%E8%A2%AB%E4%BD%8E%E4%BC%B0%E7%9A%84%E4%B8%80%E9%83%A8%E5%89%A7%23) — 11万
27. [再忙也要守住这4小时睡眠](https://s.weibo.com/weibo?q=%23%E5%86%8D%E5%BF%99%E4%B9%9F%E8%A6%81%E5%AE%88%E4%BD%8F%E8%BF%994%E5%B0%8F%E6%97%B6%E7%9D%A1%E7%9C%A0%23) — 10.8万
28. [别再被23点入睡骗了](https://s.weibo.com/weibo?q=%23%E5%88%AB%E5%86%8D%E8%A2%AB23%E7%82%B9%E5%85%A5%E7%9D%A1%E9%AA%97%E4%BA%86%23) — 10.8万
29. [王嘉尔演唱会取消粉丝现状](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%98%89%E5%B0%94%E6%BC%94%E5%94%B1%E4%BC%9A%E5%8F%96%E6%B6%88%E7%B2%89%E4%B8%9D%E7%8E%B0%E7%8A%B6%23) — 10.7万 · 新
30. [塞尔维亚首都郊区多次爆炸](https://s.weibo.com/weibo?q=%23%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E9%A6%96%E9%83%BD%E9%83%8A%E5%8C%BA%E5%A4%9A%E6%AC%A1%E7%88%86%E7%82%B8%23) — 10.7万
31. [郭晶晶真的太低调了](https://s.weibo.com/weibo?q=%23%E9%83%AD%E6%99%B6%E6%99%B6%E7%9C%9F%E7%9A%84%E5%A4%AA%E4%BD%8E%E8%B0%83%E4%BA%86%23) — 10.6万 · 新
32. [医生看穿儿子装小气拒开靶向药](https://s.weibo.com/weibo?q=%E5%8C%BB%E7%94%9F%E7%9C%8B%E7%A9%BF%E5%84%BF%E5%AD%90%E8%A3%85%E5%B0%8F%E6%B0%94%E6%8B%92%E5%BC%80%E9%9D%B6%E5%90%91%E8%8D%AF) — 10.6万 · 新
33. [郭晶晶越来越富态气场好强](https://s.weibo.com/weibo?q=%23%E9%83%AD%E6%99%B6%E6%99%B6%E8%B6%8A%E6%9D%A5%E8%B6%8A%E5%AF%8C%E6%80%81%E6%B0%94%E5%9C%BA%E5%A5%BD%E5%BC%BA%23) — 10.5万
34. [王俊凯演唱会电影票房破纪录](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E4%BF%8A%E5%87%AF%E6%BC%94%E5%94%B1%E4%BC%9A%E7%94%B5%E5%BD%B1%E7%A5%A8%E6%88%BF%E7%A0%B4%E7%BA%AA%E5%BD%95%23) — 10.5万
35. [霍震霆朱玲玲世纪婚礼](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E9%9C%87%E9%9C%86%E6%9C%B1%E7%8E%B2%E7%8E%B2%E4%B8%96%E7%BA%AA%E5%A9%9A%E7%A4%BC%23) — 10.5万 · 新
36. [何超琼陪着霍家站在酒店门口迎接宾客](https://s.weibo.com/weibo?q=%23%E4%BD%95%E8%B6%85%E7%90%BC%E9%99%AA%E7%9D%80%E9%9C%8D%E5%AE%B6%E7%AB%99%E5%9C%A8%E9%85%92%E5%BA%97%E9%97%A8%E5%8F%A3%E8%BF%8E%E6%8E%A5%E5%AE%BE%E5%AE%A2%23) — 10.5万
37. [互扇事件教师对学校公布其姓名不适](https://s.weibo.com/weibo?q=%23%E4%BA%92%E6%89%87%E4%BA%8B%E4%BB%B6%E6%95%99%E5%B8%88%E5%AF%B9%E5%AD%A6%E6%A0%A1%E5%85%AC%E5%B8%83%E5%85%B6%E5%A7%93%E5%90%8D%E4%B8%8D%E9%80%82%23) — 10.5万
38. [阿修罗把许飞厉娜cp贴删掉了](https://s.weibo.com/weibo?q=%23%E9%98%BF%E4%BF%AE%E7%BD%97%E6%8A%8A%E8%AE%B8%E9%A3%9E%E5%8E%89%E5%A8%9Ccp%E8%B4%B4%E5%88%A0%E6%8E%89%E4%BA%86%23) — 10.5万 · 新
39. [马嘉祺回复丁程鑫](https://s.weibo.com/weibo?q=%23%E9%A9%AC%E5%98%89%E7%A5%BA%E5%9B%9E%E5%A4%8D%E4%B8%81%E7%A8%8B%E9%91%AB%23) — 10.5万 · 新
40. [霍启山婚礼的嘉宾们穿着也大有讲究](https://s.weibo.com/weibo?q=%23%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A9%9A%E7%A4%BC%E7%9A%84%E5%98%89%E5%AE%BE%E4%BB%AC%E7%A9%BF%E7%9D%80%E4%B9%9F%E5%A4%A7%E6%9C%89%E8%AE%B2%E7%A9%B6%23) — 10.5万 · 新
41. [C罗生涯989球](https://s.weibo.com/weibo?q=%23C%E7%BD%97%E7%94%9F%E6%B6%AF989%E7%90%83%23) — 10.4万
42. [何超琼婚礼行头](https://s.weibo.com/weibo?q=%23%E4%BD%95%E8%B6%85%E7%90%BC%E5%A9%9A%E7%A4%BC%E8%A1%8C%E5%A4%B4%23) — 10.4万 · 新
43. [白小纯粉丝这下真拿到大结果了](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%B2%89%E4%B8%9D%E8%BF%99%E4%B8%8B%E7%9C%9F%E6%8B%BF%E5%88%B0%E5%A4%A7%E7%BB%93%E6%9E%9C%E4%BA%86%23) — 10.4万
44. [颁奖嘉宾没和王楚钦握手逗笑孙颖莎](https://s.weibo.com/weibo?q=%23%E9%A2%81%E5%A5%96%E5%98%89%E5%AE%BE%E6%B2%A1%E5%92%8C%E7%8E%8B%E6%A5%9A%E9%92%A6%E6%8F%A1%E6%89%8B%E9%80%97%E7%AC%91%E5%AD%99%E9%A2%96%E8%8E%8E%23) — 10.4万
45. [杨洋看到了救火女孩新闻](https://s.weibo.com/weibo?q=%23%E6%9D%A8%E6%B4%8B%E7%9C%8B%E5%88%B0%E4%BA%86%E6%95%91%E7%81%AB%E5%A5%B3%E5%AD%A9%E6%96%B0%E9%97%BB%23) — 10.4万
46. [qc就这样在伞兵怀里哭](https://s.weibo.com/weibo?q=%23qc%E5%B0%B1%E8%BF%99%E6%A0%B7%E5%9C%A8%E4%BC%9E%E5%85%B5%E6%80%80%E9%87%8C%E5%93%AD%23) — 10.4万
47. [昇腾芯片国产替代机会](https://s.weibo.com/weibo?q=%E6%98%87%E8%85%BE%E8%8A%AF%E7%89%87%E5%9B%BD%E4%BA%A7%E6%9B%BF%E4%BB%A3%E6%9C%BA%E4%BC%9A) — 10.4万
48. [王子璇吃瓜吃懵了](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AD%90%E7%92%87%E5%90%83%E7%93%9C%E5%90%83%E6%87%B5%E4%BA%86%23) — 10.4万 · 综艺
49. [虞书欣云初令9744险胜云之羽](https://s.weibo.com/weibo?q=%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%BA%91%E5%88%9D%E4%BB%A49744%E9%99%A9%E8%83%9C%E4%BA%91%E4%B9%8B%E7%BE%BD) — 10.4万 · 剧集
50. [徐直军称算力是AI关键](https://s.weibo.com/weibo?q=%23%E5%BE%90%E7%9B%B4%E5%86%9B%E7%A7%B0%E7%AE%97%E5%8A%9B%E6%98%AFAI%E5%85%B3%E9%94%AE%23) — 10.4万 · 新

### 抖音

1. [我的冬日雪景已上线](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%86%AC%E6%97%A5%E9%9B%AA%E6%99%AF%E5%B7%B2%E4%B8%8A%E7%BA%BF) — 1212.8万
2. [盘点航展多国飞行队名场面](https://www.douyin.com/search/%E7%9B%98%E7%82%B9%E8%88%AA%E5%B1%95%E5%A4%9A%E5%9B%BD%E9%A3%9E%E8%A1%8C%E9%98%9F%E5%90%8D%E5%9C%BA%E9%9D%A2) — 1210.5万
3. [中国为全球经济注入新动能](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E4%B8%BA%E5%85%A8%E7%90%83%E7%BB%8F%E6%B5%8E%E6%B3%A8%E5%85%A5%E6%96%B0%E5%8A%A8%E8%83%BD) — 1206.5万
4. [四级翻译 一方有难八方支援](https://www.douyin.com/search/%E5%9B%9B%E7%BA%A7%E7%BF%BB%E8%AF%91%20%E4%B8%80%E6%96%B9%E6%9C%89%E9%9A%BE%E5%85%AB%E6%96%B9%E6%94%AF%E6%8F%B4) — 1138.7万
5. [柬埔寨整治网赌电诈关停49家赌场](https://www.douyin.com/search/%E6%9F%AC%E5%9F%94%E5%AF%A8%E6%95%B4%E6%B2%BB%E7%BD%91%E8%B5%8C%E7%94%B5%E8%AF%88%E5%85%B3%E5%81%9C49%E5%AE%B6%E8%B5%8C%E5%9C%BA) — 1064万
6. [韩系高级感出片穿搭](https://www.douyin.com/search/%E9%9F%A9%E7%B3%BB%E9%AB%98%E7%BA%A7%E6%84%9F%E5%87%BA%E7%89%87%E7%A9%BF%E6%90%AD) — 1060.3万
7. [塞尔维亚爆炸已致11死](https://www.douyin.com/search/%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E7%88%86%E7%82%B8%E5%B7%B2%E8%87%B411%E6%AD%BB) — 933.9万
8. [在阿勒泰这样玩雪才有意思](https://www.douyin.com/search/%E5%9C%A8%E9%98%BF%E5%8B%92%E6%B3%B0%E8%BF%99%E6%A0%B7%E7%8E%A9%E9%9B%AA%E6%89%8D%E6%9C%89%E6%84%8F%E6%80%9D) — 921.6万
9. [穿了和穿搭是两回事](https://www.douyin.com/search/%E7%A9%BF%E4%BA%86%E5%92%8C%E7%A9%BF%E6%90%AD%E6%98%AF%E4%B8%A4%E5%9B%9E%E4%BA%8B) — 919.9万
10. [吕德华英雄会S2冠军之争](https://www.douyin.com/search/%E5%90%95%E5%BE%B7%E5%8D%8E%E8%8B%B1%E9%9B%84%E4%BC%9AS2%E5%86%A0%E5%86%9B%E4%B9%8B%E4%BA%89) — 919.3万
11. [塞尔维亚防长回应爆炸事件性质](https://www.douyin.com/search/%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E9%98%B2%E9%95%BF%E5%9B%9E%E5%BA%94%E7%88%86%E7%82%B8%E4%BA%8B%E4%BB%B6%E6%80%A7%E8%B4%A8) — 919.3万
12. [王楚钦孙颖莎获总决赛混双冠军](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A6%E5%AD%99%E9%A2%96%E8%8E%8E%E8%8E%B7%E6%80%BB%E5%86%B3%E8%B5%9B%E6%B7%B7%E5%8F%8C%E5%86%A0%E5%86%9B) — 914.6万
13. [人血白蛋白能增强免疫力吗](https://www.douyin.com/search/%E4%BA%BA%E8%A1%80%E7%99%BD%E8%9B%8B%E7%99%BD%E8%83%BD%E5%A2%9E%E5%BC%BA%E5%85%8D%E7%96%AB%E5%8A%9B%E5%90%97) — 911.9万
14. [芒市这趟不赶景点赶饭点](https://www.douyin.com/search/%E8%8A%92%E5%B8%82%E8%BF%99%E8%B6%9F%E4%B8%8D%E8%B5%B6%E6%99%AF%E7%82%B9%E8%B5%B6%E9%A5%AD%E7%82%B9) — 911万
15. [LEV战胜AG夺冠](https://www.douyin.com/search/LEV%E6%88%98%E8%83%9CAG%E5%A4%BA%E5%86%A0) — 910.3万
16. [普京与特朗普通话谈新年停火](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E4%B8%8E%E7%89%B9%E6%9C%97%E6%99%AE%E9%80%9A%E8%AF%9D%E8%B0%88%E6%96%B0%E5%B9%B4%E5%81%9C%E7%81%AB) — 909.1万
17. [王嘉尔突发不适成都演唱会取消](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E7%AA%81%E5%8F%91%E4%B8%8D%E9%80%82%E6%88%90%E9%83%BD%E6%BC%94%E5%94%B1%E4%BC%9A%E5%8F%96%E6%B6%88) — 908.1万
18. [CFM枪神杯S2总决赛](https://www.douyin.com/search/CFM%E6%9E%AA%E7%A5%9E%E6%9D%AFS2%E6%80%BB%E5%86%B3%E8%B5%9B) — 903.4万
19. [秋冬女生的年度风格穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%A5%B3%E7%94%9F%E7%9A%84%E5%B9%B4%E5%BA%A6%E9%A3%8E%E6%A0%BC%E7%A9%BF%E6%90%AD) — 849.8万
20. [黑帮来了个甜心老大](https://www.douyin.com/search/%E9%BB%91%E5%B8%AE%E6%9D%A5%E4%BA%86%E4%B8%AA%E7%94%9C%E5%BF%83%E8%80%81%E5%A4%A7) — 848万
21. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 847万
22. [河南迎新一轮雨雪](https://www.douyin.com/search/%E6%B2%B3%E5%8D%97%E8%BF%8E%E6%96%B0%E4%B8%80%E8%BD%AE%E9%9B%A8%E9%9B%AA) — 820万
23. [云初自证堪比滴血认亲](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E8%87%AA%E8%AF%81%E5%A0%AA%E6%AF%94%E6%BB%B4%E8%A1%80%E8%AE%A4%E4%BA%B2) — 819.3万
24. [霍启刚现身霍启山婚礼迎接宾客](https://www.douyin.com/search/%E9%9C%8D%E5%90%AF%E5%88%9A%E7%8E%B0%E8%BA%AB%E9%9C%8D%E5%90%AF%E5%B1%B1%E5%A9%9A%E7%A4%BC%E8%BF%8E%E6%8E%A5%E5%AE%BE%E5%AE%A2) — 817万
25. [云初令楚翊的暗恋太明显了](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E6%A5%9A%E7%BF%8A%E7%9A%84%E6%9A%97%E6%81%8B%E5%A4%AA%E6%98%8E%E6%98%BE%E4%BA%86) — 815.3万
26. [甲亢哥世界第一高桥蹦极](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E4%B8%96%E7%95%8C%E7%AC%AC%E4%B8%80%E9%AB%98%E6%A1%A5%E8%B9%A6%E6%9E%81) — 812.9万
27. [终于等到虞书欣不够名台词](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E7%AD%89%E5%88%B0%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%B8%8D%E5%A4%9F%E5%90%8D%E5%8F%B0%E8%AF%8D) — 798.9万
28. [四级答案](https://www.douyin.com/search/%E5%9B%9B%E7%BA%A7%E7%AD%94%E6%A1%88) — 793.7万
29. [全员进入豆包听写时代](https://www.douyin.com/search/%E5%85%A8%E5%91%98%E8%BF%9B%E5%85%A5%E8%B1%86%E5%8C%85%E5%90%AC%E5%86%99%E6%97%B6%E4%BB%A3) — 783.3万
30. [井胧井迪临沂演唱会](https://www.douyin.com/search/%E4%BA%95%E8%83%A7%E4%BA%95%E8%BF%AA%E4%B8%B4%E6%B2%82%E6%BC%94%E5%94%B1%E4%BC%9A) — 778.8万
31. [三角洲纵横巅峰赛省钱配装焚决](https://www.douyin.com/search/%E4%B8%89%E8%A7%92%E6%B4%B2%E7%BA%B5%E6%A8%AA%E5%B7%85%E5%B3%B0%E8%B5%9B%E7%9C%81%E9%92%B1%E9%85%8D%E8%A3%85%E7%84%9A%E5%86%B3) — 776.8万
32. [六级翻译](https://www.douyin.com/search/%E5%85%AD%E7%BA%A7%E7%BF%BB%E8%AF%91) — 776.8万
33. [蓝牙正在配对中](https://www.douyin.com/search/%E8%93%9D%E7%89%99%E6%AD%A3%E5%9C%A8%E9%85%8D%E5%AF%B9%E4%B8%AD) — 775.7万
34. [甲亢哥在广州体验划龙舟](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%9C%A8%E5%B9%BF%E5%B7%9E%E4%BD%93%E9%AA%8C%E5%88%92%E9%BE%99%E8%88%9F) — 774.8万
35. [以上就是2026的全部内容了](https://www.douyin.com/search/%E4%BB%A5%E4%B8%8A%E5%B0%B1%E6%98%AF2026%E7%9A%84%E5%85%A8%E9%83%A8%E5%86%85%E5%AE%B9%E4%BA%86) — 774.2万
36. [黄景瑜现发转场都是神图回忆杀](https://www.douyin.com/search/%E9%BB%84%E6%99%AF%E7%91%9C%E7%8E%B0%E5%8F%91%E8%BD%AC%E5%9C%BA%E9%83%BD%E6%98%AF%E7%A5%9E%E5%9B%BE%E5%9B%9E%E5%BF%86%E6%9D%80) — 773.2万
37. [一张照片回到小时候](https://www.douyin.com/search/%E4%B8%80%E5%BC%A0%E7%85%A7%E7%89%87%E5%9B%9E%E5%88%B0%E5%B0%8F%E6%97%B6%E5%80%99) — 773.1万
38. [六级作文](https://www.douyin.com/search/%E5%85%AD%E7%BA%A7%E4%BD%9C%E6%96%87) — 772.9万
39. [雪化作泪滴转场](https://www.douyin.com/search/%E9%9B%AA%E5%8C%96%E4%BD%9C%E6%B3%AA%E6%BB%B4%E8%BD%AC%E5%9C%BA) — 772.6万
40. [四级翻译](https://www.douyin.com/search/%E5%9B%9B%E7%BA%A7%E7%BF%BB%E8%AF%91) — 771.9万
41. [韩系淡人美女感穿搭思路](https://www.douyin.com/search/%E9%9F%A9%E7%B3%BB%E6%B7%A1%E4%BA%BA%E7%BE%8E%E5%A5%B3%E6%84%9F%E7%A9%BF%E6%90%AD%E6%80%9D%E8%B7%AF) — 771.2万
42. [猛虎猛虎咔咔咔](https://www.douyin.com/search/%E7%8C%9B%E8%99%8E%E7%8C%9B%E8%99%8E%E5%92%94%E5%92%94%E5%92%94) — 770.1万
43. [出发团八个人唱了五首歌](https://www.douyin.com/search/%E5%87%BA%E5%8F%91%E5%9B%A2%E5%85%AB%E4%B8%AA%E4%BA%BA%E5%94%B1%E4%BA%86%E4%BA%94%E9%A6%96%E6%AD%8C) — 769.7万
44. [2027奥特曼新作商标曝光](https://www.douyin.com/search/2027%E5%A5%A5%E7%89%B9%E6%9B%BC%E6%96%B0%E4%BD%9C%E5%95%86%E6%A0%87%E6%9B%9D%E5%85%89) — 769.6万
45. [终于找到适合本命年穿的红裙](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E6%89%BE%E5%88%B0%E9%80%82%E5%90%88%E6%9C%AC%E5%91%BD%E5%B9%B4%E7%A9%BF%E7%9A%84%E7%BA%A2%E8%A3%99) — 769.2万
46. [小帅宝喜人奇妙夜3黑马](https://www.douyin.com/search/%E5%B0%8F%E5%B8%85%E5%AE%9D%E5%96%9C%E4%BA%BA%E5%A5%87%E5%A6%99%E5%A4%9C3%E9%BB%91%E9%A9%AC) — 768.8万
47. [古都西安迎来ONER的红色暴风雪](https://www.douyin.com/search/%E5%8F%A4%E9%83%BD%E8%A5%BF%E5%AE%89%E8%BF%8E%E6%9D%A5ONER%E7%9A%84%E7%BA%A2%E8%89%B2%E6%9A%B4%E9%A3%8E%E9%9B%AA) — 768.7万
48. [51岁德爷回归单挑荒野](https://www.douyin.com/search/51%E5%B2%81%E5%BE%B7%E7%88%B7%E5%9B%9E%E5%BD%92%E5%8D%95%E6%8C%91%E8%8D%92%E9%87%8E) — 768.7万
49. [火场追凶一把火照豪门真相](https://www.douyin.com/search/%E7%81%AB%E5%9C%BA%E8%BF%BD%E5%87%B6%E4%B8%80%E6%8A%8A%E7%81%AB%E7%85%A7%E8%B1%AA%E9%97%A8%E7%9C%9F%E7%9B%B8) — 768.2万
50. [反复播放唐嫣横屏抖音](https://www.douyin.com/search/%E5%8F%8D%E5%A4%8D%E6%92%AD%E6%94%BE%E5%94%90%E5%AB%A3%E6%A8%AA%E5%B1%8F%E6%8A%96%E9%9F%B3) — 767.3万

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
