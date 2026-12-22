# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-22 16:18**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [白小纯芭莎男士开售](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E8%8A%AD%E8%8E%8E%E7%94%B7%E5%A3%AB%E5%BC%80%E5%94%AE) — 127.9万 · 新
2. [公司让41名员工替公司贷款5000万](https://s.weibo.com/weibo?q=%23%E5%85%AC%E5%8F%B8%E8%AE%A941%E5%90%8D%E5%91%98%E5%B7%A5%E6%9B%BF%E5%85%AC%E5%8F%B8%E8%B4%B7%E6%AC%BE5000%E4%B8%87%23) — 121.8万 · 新
3. [青稚说我给礼根复仇](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E8%AF%B4%E6%88%91%E7%BB%99%E7%A4%BC%E6%A0%B9%E5%A4%8D%E4%BB%87%23) — 120.8万 · 热
4. [情深深雨濛濛本世纪最伟大的改编](https://s.weibo.com/weibo?q=%23%E6%83%85%E6%B7%B1%E6%B7%B1%E9%9B%A8%E6%BF%9B%E6%BF%9B%E6%9C%AC%E4%B8%96%E7%BA%AA%E6%9C%80%E4%BC%9F%E5%A4%A7%E7%9A%84%E6%94%B9%E7%BC%96%23) — 114万 · 热
5. [超六成年轻人反向给父母悄悄兜底](https://s.weibo.com/weibo?q=%23%E8%B6%85%E5%85%AD%E6%88%90%E5%B9%B4%E8%BD%BB%E4%BA%BA%E5%8F%8D%E5%90%91%E7%BB%99%E7%88%B6%E6%AF%8D%E6%82%84%E6%82%84%E5%85%9C%E5%BA%95%23) — 113万 · 新
6. [中央农村工作会议释放多重信号](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%A4%AE%E5%86%9C%E6%9D%91%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%E9%87%8A%E6%94%BE%E5%A4%9A%E9%87%8D%E4%BF%A1%E5%8F%B7%23) — 88.7万 · 新
7. [火锅店女员工朝男顾客下跪](https://s.weibo.com/weibo?q=%23%E7%81%AB%E9%94%85%E5%BA%97%E5%A5%B3%E5%91%98%E5%B7%A5%E6%9C%9D%E7%94%B7%E9%A1%BE%E5%AE%A2%E4%B8%8B%E8%B7%AA%23) — 82.1万 · 新
8. [上海 打不到车](https://s.weibo.com/weibo?q=%E4%B8%8A%E6%B5%B7+%E6%89%93%E4%B8%8D%E5%88%B0%E8%BD%A6) — 80.4万 · 新
9. [DeepSeek将向普通用户收费](https://s.weibo.com/weibo?q=%23DeepSeek%E5%B0%86%E5%90%91%E6%99%AE%E9%80%9A%E7%94%A8%E6%88%B7%E6%94%B6%E8%B4%B9%23) — 76.6万
10. [近年多名吃播离世](https://s.weibo.com/weibo?q=%23%E8%BF%91%E5%B9%B4%E5%A4%9A%E5%90%8D%E5%90%83%E6%92%AD%E7%A6%BB%E4%B8%96%23) — 75.3万 · 热
11. [咸鱼飞升](https://s.weibo.com/weibo?q=%E5%92%B8%E9%B1%BC%E9%A3%9E%E5%8D%87) — 73.1万 · 新
12. [农资保供稳价助力粮食增产](https://s.weibo.com/weibo?q=%23%E5%86%9C%E8%B5%84%E4%BF%9D%E4%BE%9B%E7%A8%B3%E4%BB%B7%E5%8A%A9%E5%8A%9B%E7%B2%AE%E9%A3%9F%E5%A2%9E%E4%BA%A7%23) — 65.4万 · 新
13. [多地发展活力持续释放](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E5%9C%B0%E5%8F%91%E5%B1%95%E6%B4%BB%E5%8A%9B%E6%8C%81%E7%BB%AD%E9%87%8A%E6%94%BE%23) — 64.8万 · 新
14. [世行看好中国经济](https://s.weibo.com/weibo?q=%23%E4%B8%96%E8%A1%8C%E7%9C%8B%E5%A5%BD%E4%B8%AD%E5%9B%BD%E7%BB%8F%E6%B5%8E%23) — 61.8万
15. [东京楼市崩了](https://s.weibo.com/weibo?q=%23%E4%B8%9C%E4%BA%AC%E6%A5%BC%E5%B8%82%E5%B4%A9%E4%BA%86%23) — 60万
16. [PEL处罚该公开依据](https://s.weibo.com/weibo?q=PEL%E5%A4%84%E7%BD%9A%E8%AF%A5%E5%85%AC%E5%BC%80%E4%BE%9D%E6%8D%AE) — 56.8万 · 新
17. [曝杜兰特粗口回复耐克](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%9D%9C%E5%85%B0%E7%89%B9%E7%B2%97%E5%8F%A3%E5%9B%9E%E5%A4%8D%E8%80%90%E5%85%8B%23) — 56万 · 新
18. [冬至](https://s.weibo.com/weibo?q=%E5%86%AC%E8%87%B3) — 55.3万 · 新
19. [朋友圈把所有人塞进一个观众席](https://s.weibo.com/weibo?q=%E6%9C%8B%E5%8F%8B%E5%9C%88%E6%8A%8A%E6%89%80%E6%9C%89%E4%BA%BA%E5%A1%9E%E8%BF%9B%E4%B8%80%E4%B8%AA%E8%A7%82%E4%BC%97%E5%B8%AD) — 53.9万
20. [青稚杂志](https://s.weibo.com/weibo?q=%E9%9D%92%E7%A8%9A%E6%9D%82%E5%BF%97) — 46.5万 · 新
21. [上海网约司机称努努力能日赚1300元](https://s.weibo.com/weibo?q=%23%E4%B8%8A%E6%B5%B7%E7%BD%91%E7%BA%A6%E5%8F%B8%E6%9C%BA%E7%A7%B0%E5%8A%AA%E5%8A%AA%E5%8A%9B%E8%83%BD%E6%97%A5%E8%B5%9A1300%E5%85%83%23) — 44万 · 新
22. [蛟龙号升级后完成7000米级海试](https://s.weibo.com/weibo?q=%23%E8%9B%9F%E9%BE%99%E5%8F%B7%E5%8D%87%E7%BA%A7%E5%90%8E%E5%AE%8C%E6%88%907000%E7%B1%B3%E7%BA%A7%E6%B5%B7%E8%AF%95%23) — 42.9万
23. [宫百万事件 反转](https://s.weibo.com/weibo?q=%E5%AE%AB%E7%99%BE%E4%B8%87%E4%BA%8B%E4%BB%B6+%E5%8F%8D%E8%BD%AC) — 42.7万
24. [大胃王吃播网红集体塌房](https://s.weibo.com/weibo?q=%23%E5%A4%A7%E8%83%83%E7%8E%8B%E5%90%83%E6%92%AD%E7%BD%91%E7%BA%A2%E9%9B%86%E4%BD%93%E5%A1%8C%E6%88%BF%23) — 41.7万 · 新
25. [胡先煦下意识就护住了李宛妲的头](https://s.weibo.com/weibo?q=%23%E8%83%A1%E5%85%88%E7%85%A6%E4%B8%8B%E6%84%8F%E8%AF%86%E5%B0%B1%E6%8A%A4%E4%BD%8F%E4%BA%86%E6%9D%8E%E5%AE%9B%E5%A6%B2%E7%9A%84%E5%A4%B4%23) — 41.4万 · 新
26. [女童误饮液体身亡厂家称硫酸后改口](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E7%AB%A5%E8%AF%AF%E9%A5%AE%E6%B6%B2%E4%BD%93%E8%BA%AB%E4%BA%A1%E5%8E%82%E5%AE%B6%E7%A7%B0%E7%A1%AB%E9%85%B8%E5%90%8E%E6%94%B9%E5%8F%A3%23) — 41.2万
27. [甲亢哥取消东京直播后发中国行内容](https://s.weibo.com/weibo?q=%23%E7%94%B2%E4%BA%A2%E5%93%A5%E5%8F%96%E6%B6%88%E4%B8%9C%E4%BA%AC%E7%9B%B4%E6%92%AD%E5%90%8E%E5%8F%91%E4%B8%AD%E5%9B%BD%E8%A1%8C%E5%86%85%E5%AE%B9%23) — 40万 · 新
28. [赵今麦窦骁看了宋威龙的包都在笑](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%BB%8A%E9%BA%A6%E7%AA%A6%E9%AA%81%E7%9C%8B%E4%BA%86%E5%AE%8B%E5%A8%81%E9%BE%99%E7%9A%84%E5%8C%85%E9%83%BD%E5%9C%A8%E7%AC%91%23) — 39.6万 · 新
29. [执金钗 嫁金钗](https://s.weibo.com/weibo?q=%E6%89%A7%E9%87%91%E9%92%97+%E5%AB%81%E9%87%91%E9%92%97) — 39万 · 剧集
30. [宝马回应5系起售价不足23万](https://s.weibo.com/weibo?q=%23%E5%AE%9D%E9%A9%AC%E5%9B%9E%E5%BA%945%E7%B3%BB%E8%B5%B7%E5%94%AE%E4%BB%B7%E4%B8%8D%E8%B6%B323%E4%B8%87%23) — 38.7万
31. [方向盘加热只给2次试用](https://s.weibo.com/weibo?q=%23%E6%96%B9%E5%90%91%E7%9B%98%E5%8A%A0%E7%83%AD%E5%8F%AA%E7%BB%992%E6%AC%A1%E8%AF%95%E7%94%A8%23) — 38.6万
32. [B站跨晚先官宣歌单](https://s.weibo.com/weibo?q=%23B%E7%AB%99%E8%B7%A8%E6%99%9A%E5%85%88%E5%AE%98%E5%AE%A3%E6%AD%8C%E5%8D%95%23) — 38.5万 · 演出
33. [胡先煦唯一官宣女友刁卓](https://s.weibo.com/weibo?q=%23%E8%83%A1%E5%85%88%E7%85%A6%E5%94%AF%E4%B8%80%E5%AE%98%E5%AE%A3%E5%A5%B3%E5%8F%8B%E5%88%81%E5%8D%93%23) — 38.4万 · 热
34. [贾玲回归录制王牌对王牌](https://s.weibo.com/weibo?q=%23%E8%B4%BE%E7%8E%B2%E5%9B%9E%E5%BD%92%E5%BD%95%E5%88%B6%E7%8E%8B%E7%89%8C%E5%AF%B9%E7%8E%8B%E7%89%8C%23) — 38.3万 · 热
35. [虞书欣 抖音](https://s.weibo.com/weibo?q=%E8%99%9E%E4%B9%A6%E6%AC%A3+%E6%8A%96%E9%9F%B3) — 38.1万 · 热
36. [女友癌症去世他逃跑愧疚十年](https://s.weibo.com/weibo?q=%E5%A5%B3%E5%8F%8B%E7%99%8C%E7%97%87%E5%8E%BB%E4%B8%96%E4%BB%96%E9%80%83%E8%B7%91%E6%84%A7%E7%96%9A%E5%8D%81%E5%B9%B4) — 38万 · 热
37. [袁冰妍被判赔超2500万](https://s.weibo.com/weibo?q=%23%E8%A2%81%E5%86%B0%E5%A6%8D%E8%A2%AB%E5%88%A4%E8%B5%94%E8%B6%852500%E4%B8%87%23) — 37.8万
38. [影院飘出脚臭全场暂停找源头](https://s.weibo.com/weibo?q=%23%E5%BD%B1%E9%99%A2%E9%A3%98%E5%87%BA%E8%84%9A%E8%87%AD%E5%85%A8%E5%9C%BA%E6%9A%82%E5%81%9C%E6%89%BE%E6%BA%90%E5%A4%B4%23) — 37.8万
39. [刁卓 刁海明女儿](https://s.weibo.com/weibo?q=%E5%88%81%E5%8D%93+%E5%88%81%E6%B5%B7%E6%98%8E%E5%A5%B3%E5%84%BF) — 37.7万 · 新
40. [东方跨年第一波阵容](https://s.weibo.com/weibo?q=%23%E4%B8%9C%E6%96%B9%E8%B7%A8%E5%B9%B4%E7%AC%AC%E4%B8%80%E6%B3%A2%E9%98%B5%E5%AE%B9%23) — 37.2万 · 新
41. [宫百万主人被曝放弃认领连夜回国](https://s.weibo.com/weibo?q=%E5%AE%AB%E7%99%BE%E4%B8%87%E4%B8%BB%E4%BA%BA%E8%A2%AB%E6%9B%9D%E6%94%BE%E5%BC%83%E8%AE%A4%E9%A2%86%E8%BF%9E%E5%A4%9C%E5%9B%9E%E5%9B%BD) — 37万 · 热
42. [粉丝破亿只有四人谢娜第一](https://s.weibo.com/weibo?q=%23%E7%B2%89%E4%B8%9D%E7%A0%B4%E4%BA%BF%E5%8F%AA%E6%9C%89%E5%9B%9B%E4%BA%BA%E8%B0%A2%E5%A8%9C%E7%AC%AC%E4%B8%80%23) — 36.8万 · 新
43. [张雪峰女儿入座后只有她脚下一片雪](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E9%9B%AA%E5%B3%B0%E5%A5%B3%E5%84%BF%E5%85%A5%E5%BA%A7%E5%90%8E%E5%8F%AA%E6%9C%89%E5%A5%B9%E8%84%9A%E4%B8%8B%E4%B8%80%E7%89%87%E9%9B%AA%23) — 36.7万 · 新
44. [A股](https://s.weibo.com/weibo?q=A%E8%82%A1) — 36万 · 新
45. [胡先煦当年认爱有多干脆](https://s.weibo.com/weibo?q=%23%E8%83%A1%E5%85%88%E7%85%A6%E5%BD%93%E5%B9%B4%E8%AE%A4%E7%88%B1%E6%9C%89%E5%A4%9A%E5%B9%B2%E8%84%86%23) — 35.8万
46. [胡先煦的喜欢真的偷偷藏不住了](https://s.weibo.com/weibo?q=%23%E8%83%A1%E5%85%88%E7%85%A6%E7%9A%84%E5%96%9C%E6%AC%A2%E7%9C%9F%E7%9A%84%E5%81%B7%E5%81%B7%E8%97%8F%E4%B8%8D%E4%BD%8F%E4%BA%86%23) — 35.7万 · 新
47. [李宛妲就是那个秋千上的小女孩](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E5%AE%9B%E5%A6%B2%E5%B0%B1%E6%98%AF%E9%82%A3%E4%B8%AA%E7%A7%8B%E5%8D%83%E4%B8%8A%E7%9A%84%E5%B0%8F%E5%A5%B3%E5%AD%A9%23) — 35.6万 · 新
48. [宫百万现状](https://s.weibo.com/weibo?q=%23%E5%AE%AB%E7%99%BE%E4%B8%87%E7%8E%B0%E7%8A%B6%23) — 35.5万 · 新
49. [蝶证官宣开机](https://s.weibo.com/weibo?q=%23%E8%9D%B6%E8%AF%81%E5%AE%98%E5%AE%A3%E5%BC%80%E6%9C%BA%23) — 35.2万 · 新
50. [东北人在广东冻到怀疑人生](https://s.weibo.com/weibo?q=%E4%B8%9C%E5%8C%97%E4%BA%BA%E5%9C%A8%E5%B9%BF%E4%B8%9C%E5%86%BB%E5%88%B0%E6%80%80%E7%96%91%E4%BA%BA%E7%94%9F) — 34.7万 · 新

### 抖音

1. [塞尔维亚前总理武切维奇被捕](https://www.douyin.com/search/%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A%E5%89%8D%E6%80%BB%E7%90%86%E6%AD%A6%E5%88%87%E7%BB%B4%E5%A5%87%E8%A2%AB%E6%8D%95) — 1210.1万
2. [杨瀚森复出砍4分2篮板2助攻](https://www.douyin.com/search/%E6%9D%A8%E7%80%9A%E6%A3%AE%E5%A4%8D%E5%87%BA%E7%A0%8D4%E5%88%862%E7%AF%AE%E6%9D%BF2%E5%8A%A9%E6%94%BB) — 1206万
3. [SpaceX取消星舰第16次试飞](https://www.douyin.com/search/SpaceX%E5%8F%96%E6%B6%88%E6%98%9F%E8%88%B0%E7%AC%AC16%E6%AC%A1%E8%AF%95%E9%A3%9E) — 1167.2万
4. [耐克终止与杜兰特合作](https://www.douyin.com/search/%E8%80%90%E5%85%8B%E7%BB%88%E6%AD%A2%E4%B8%8E%E6%9D%9C%E5%85%B0%E7%89%B9%E5%90%88%E4%BD%9C) — 1165.2万
5. [AG领域直播念不雅ID被处罚](https://www.douyin.com/search/AG%E9%A2%86%E5%9F%9F%E7%9B%B4%E6%92%AD%E5%BF%B5%E4%B8%8D%E9%9B%85ID%E8%A2%AB%E5%A4%84%E7%BD%9A) — 1163.4万
6. [世行上调2026年中国经济增速预期](https://www.douyin.com/search/%E4%B8%96%E8%A1%8C%E4%B8%8A%E8%B0%832026%E5%B9%B4%E4%B8%AD%E5%9B%BD%E7%BB%8F%E6%B5%8E%E5%A2%9E%E9%80%9F%E9%A2%84%E6%9C%9F) — 1156.3万
7. [A股开盘](https://www.douyin.com/search/A%E8%82%A1%E5%BC%80%E7%9B%98) — 1144.9万
8. [中央农村工作会议释放多重信号](https://www.douyin.com/search/%E4%B8%AD%E5%A4%AE%E5%86%9C%E6%9D%91%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%E9%87%8A%E6%94%BE%E5%A4%9A%E9%87%8D%E4%BF%A1%E5%8F%B7) — 1139万
9. [我国快递年业务量突破2000亿件](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E5%BF%AB%E9%80%92%E5%B9%B4%E4%B8%9A%E5%8A%A1%E9%87%8F%E7%AA%81%E7%A0%B42000%E4%BA%BF%E4%BB%B6) — 1138.1万
10. [浙江省委原书记易炼红被双开](https://www.douyin.com/search/%E6%B5%99%E6%B1%9F%E7%9C%81%E5%A7%94%E5%8E%9F%E4%B9%A6%E8%AE%B0%E6%98%93%E7%82%BC%E7%BA%A2%E8%A2%AB%E5%8F%8C%E5%BC%80) — 1133.2万
11. [我的饺子肥嘟嘟的](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E9%A5%BA%E5%AD%90%E8%82%A5%E5%98%9F%E5%98%9F%E7%9A%84) — 1131.2万
12. [星舰第16次试飞发射成功](https://www.douyin.com/search/%E6%98%9F%E8%88%B0%E7%AC%AC16%E6%AC%A1%E8%AF%95%E9%A3%9E%E5%8F%91%E5%B0%84%E6%88%90%E5%8A%9F) — 1110.2万
13. [一般不外传的冬至饺子配方](https://www.douyin.com/search/%E4%B8%80%E8%88%AC%E4%B8%8D%E5%A4%96%E4%BC%A0%E7%9A%84%E5%86%AC%E8%87%B3%E9%A5%BA%E5%AD%90%E9%85%8D%E6%96%B9) — 1067.8万
14. [黄蜂107:96战胜76人](https://www.douyin.com/search/%E9%BB%84%E8%9C%82107:96%E6%88%98%E8%83%9C76%E4%BA%BA) — 1066.2万
15. [送一杯奶茶给2026收个官](https://www.douyin.com/search/%E9%80%81%E4%B8%80%E6%9D%AF%E5%A5%B6%E8%8C%B6%E7%BB%992026%E6%94%B6%E4%B8%AA%E5%AE%98) — 1061.5万
16. [年末聚会穿搭没有对手](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E8%81%9A%E4%BC%9A%E7%A9%BF%E6%90%AD%E6%B2%A1%E6%9C%89%E5%AF%B9%E6%89%8B) — 1057.1万
17. [冬至我就这样发](https://www.douyin.com/search/%E5%86%AC%E8%87%B3%E6%88%91%E5%B0%B1%E8%BF%99%E6%A0%B7%E5%8F%91) — 1048.3万
18. [白昼最短幸福最长](https://www.douyin.com/search/%E7%99%BD%E6%98%BC%E6%9C%80%E7%9F%AD%E5%B9%B8%E7%A6%8F%E6%9C%80%E9%95%BF) — 1040.9万
19. [著名播音员徐曼逝世享年86岁](https://www.douyin.com/search/%E8%91%97%E5%90%8D%E6%92%AD%E9%9F%B3%E5%91%98%E5%BE%90%E6%9B%BC%E9%80%9D%E4%B8%96%E4%BA%AB%E5%B9%B486%E5%B2%81) — 943.7万
20. [阿森纳3:2击败曼联](https://www.douyin.com/search/%E9%98%BF%E6%A3%AE%E7%BA%B33:2%E5%87%BB%E8%B4%A5%E6%9B%BC%E8%81%94) — 943.7万
21. [吴宜泽9:3击败周跃龙夺冠](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD9:3%E5%87%BB%E8%B4%A5%E5%91%A8%E8%B7%83%E9%BE%99%E5%A4%BA%E5%86%A0) — 943万
22. [阿斯顿维拉2:0切尔西](https://www.douyin.com/search/%E9%98%BF%E6%96%AF%E9%A1%BF%E7%BB%B4%E6%8B%892:0%E5%88%87%E5%B0%94%E8%A5%BF) — 942万
23. [这一口非遗是冬至的仪式感](https://www.douyin.com/search/%E8%BF%99%E4%B8%80%E5%8F%A3%E9%9D%9E%E9%81%97%E6%98%AF%E5%86%AC%E8%87%B3%E7%9A%84%E4%BB%AA%E5%BC%8F%E6%84%9F) — 941.2万
24. [火影妖怪自来也全技能爆料](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%A6%96%E6%80%AA%E8%87%AA%E6%9D%A5%E4%B9%9F%E5%85%A8%E6%8A%80%E8%83%BD%E7%88%86%E6%96%99) — 940.9万
25. [DeepSeek将首次向普通用户收费](https://www.douyin.com/search/DeepSeek%E5%B0%86%E9%A6%96%E6%AC%A1%E5%90%91%E6%99%AE%E9%80%9A%E7%94%A8%E6%88%B7%E6%94%B6%E8%B4%B9) — 940.7万
26. [浙BA苍南队84:72战胜宁波队](https://www.douyin.com/search/%E6%B5%99BA%E8%8B%8D%E5%8D%97%E9%98%9F84:72%E6%88%98%E8%83%9C%E5%AE%81%E6%B3%A2%E9%98%9F) — 940.5万
27. [护航辨谣止暴](https://www.douyin.com/search/%E6%8A%A4%E8%88%AA%E8%BE%A8%E8%B0%A3%E6%AD%A2%E6%9A%B4) — 937.4万
28. [2026年度记忆生成中](https://www.douyin.com/search/2026%E5%B9%B4%E5%BA%A6%E8%AE%B0%E5%BF%86%E7%94%9F%E6%88%90%E4%B8%AD) — 936.1万
29. [一条视频带你了解冬至](https://www.douyin.com/search/%E4%B8%80%E6%9D%A1%E8%A7%86%E9%A2%91%E5%B8%A6%E4%BD%A0%E4%BA%86%E8%A7%A3%E5%86%AC%E8%87%B3) — 932.5万
30. [一起开冬至饺子盲盒](https://www.douyin.com/search/%E4%B8%80%E8%B5%B7%E5%BC%80%E5%86%AC%E8%87%B3%E9%A5%BA%E5%AD%90%E7%9B%B2%E7%9B%92) — 925.9万
31. [2026敬每一个认真生活的你](https://www.douyin.com/search/2026%E6%95%AC%E6%AF%8F%E4%B8%80%E4%B8%AA%E8%AE%A4%E7%9C%9F%E7%94%9F%E6%B4%BB%E7%9A%84%E4%BD%A0) — 925.4万
32. [泸州花坛藏尸案二审开庭](https://www.douyin.com/search/%E6%B3%B8%E5%B7%9E%E8%8A%B1%E5%9D%9B%E8%97%8F%E5%B0%B8%E6%A1%88%E4%BA%8C%E5%AE%A1%E5%BC%80%E5%BA%AD) — 925.2万
33. [2026年抖音最火的音乐全在这了](https://www.douyin.com/search/2026%E5%B9%B4%E6%8A%96%E9%9F%B3%E6%9C%80%E7%81%AB%E7%9A%84%E9%9F%B3%E4%B9%90%E5%85%A8%E5%9C%A8%E8%BF%99%E4%BA%86) — 924.5万
34. [用一篇长文回顾我的2026](https://www.douyin.com/search/%E7%94%A8%E4%B8%80%E7%AF%87%E9%95%BF%E6%96%87%E5%9B%9E%E9%A1%BE%E6%88%91%E7%9A%842026) — 923.9万
35. [鸣潮新联邦上线](https://www.douyin.com/search/%E9%B8%A3%E6%BD%AE%E6%96%B0%E8%81%94%E9%82%A6%E4%B8%8A%E7%BA%BF) — 922万
36. [“80后死亡超千万”数据不实](https://www.douyin.com/search/%E2%80%9C80%E5%90%8E%E6%AD%BB%E4%BA%A1%E8%B6%85%E5%8D%83%E4%B8%87%E2%80%9D%E6%95%B0%E6%8D%AE%E4%B8%8D%E5%AE%9E) — 920.5万
37. [EDG无畏契约分部官宣Rossy加盟](https://www.douyin.com/search/EDG%E6%97%A0%E7%95%8F%E5%A5%91%E7%BA%A6%E5%88%86%E9%83%A8%E5%AE%98%E5%AE%A3Rossy%E5%8A%A0%E7%9B%9F) — 919.9万
38. [羊年贺岁纪念币纪念钞今晚开启预约](https://www.douyin.com/search/%E7%BE%8A%E5%B9%B4%E8%B4%BA%E5%B2%81%E7%BA%AA%E5%BF%B5%E5%B8%81%E7%BA%AA%E5%BF%B5%E9%92%9E%E4%BB%8A%E6%99%9A%E5%BC%80%E5%90%AF%E9%A2%84%E7%BA%A6) — 918.8万
39. [湖人险胜步行者](https://www.douyin.com/search/%E6%B9%96%E4%BA%BA%E9%99%A9%E8%83%9C%E6%AD%A5%E8%A1%8C%E8%80%85) — 918.2万
40. [新规落地后上海网约车现状如何](https://www.douyin.com/search/%E6%96%B0%E8%A7%84%E8%90%BD%E5%9C%B0%E5%90%8E%E4%B8%8A%E6%B5%B7%E7%BD%91%E7%BA%A6%E8%BD%A6%E7%8E%B0%E7%8A%B6%E5%A6%82%E4%BD%95) — 914.2万
41. [黑板拍照流水线轻松搞定](https://www.douyin.com/search/%E9%BB%91%E6%9D%BF%E6%8B%8D%E7%85%A7%E6%B5%81%E6%B0%B4%E7%BA%BF%E8%BD%BB%E6%9D%BE%E6%90%9E%E5%AE%9A) — 914万
42. [你不买别摸我的霉豆腐](https://www.douyin.com/search/%E4%BD%A0%E4%B8%8D%E4%B9%B0%E5%88%AB%E6%91%B8%E6%88%91%E7%9A%84%E9%9C%89%E8%B1%86%E8%85%90) — 912.8万
43. [全民进入大回忆时代](https://www.douyin.com/search/%E5%85%A8%E6%B0%91%E8%BF%9B%E5%85%A5%E5%A4%A7%E5%9B%9E%E5%BF%86%E6%97%B6%E4%BB%A3) — 912万
44. [围巾万能百搭系法](https://www.douyin.com/search/%E5%9B%B4%E5%B7%BE%E4%B8%87%E8%83%BD%E7%99%BE%E6%90%AD%E7%B3%BB%E6%B3%95) — 904.7万
45. [高级感韩系出片穿搭](https://www.douyin.com/search/%E9%AB%98%E7%BA%A7%E6%84%9F%E9%9F%A9%E7%B3%BB%E5%87%BA%E7%89%87%E7%A9%BF%E6%90%AD) — 904.3万
46. [跨年夜神图就这样美美预制](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E5%A4%9C%E7%A5%9E%E5%9B%BE%E5%B0%B1%E8%BF%99%E6%A0%B7%E7%BE%8E%E7%BE%8E%E9%A2%84%E5%88%B6) — 904万
47. [冬至饺子版本又更新了](https://www.douyin.com/search/%E5%86%AC%E8%87%B3%E9%A5%BA%E5%AD%90%E7%89%88%E6%9C%AC%E5%8F%88%E6%9B%B4%E6%96%B0%E4%BA%86) — 897.5万
48. [心诉方蕙指认男友是帮凶](https://www.douyin.com/search/%E5%BF%83%E8%AF%89%E6%96%B9%E8%95%99%E6%8C%87%E8%AE%A4%E7%94%B7%E5%8F%8B%E6%98%AF%E5%B8%AE%E5%87%B6) — 889.8万
49. [国内成品油价格预计下调](https://www.douyin.com/search/%E5%9B%BD%E5%86%85%E6%88%90%E5%93%81%E6%B2%B9%E4%BB%B7%E6%A0%BC%E9%A2%84%E8%AE%A1%E4%B8%8B%E8%B0%83) — 889.3万
50. [我给喜羊羊与灰太狼做了新春视频](https://www.douyin.com/search/%E6%88%91%E7%BB%99%E5%96%9C%E7%BE%8A%E7%BE%8A%E4%B8%8E%E7%81%B0%E5%A4%AA%E7%8B%BC%E5%81%9A%E4%BA%86%E6%96%B0%E6%98%A5%E8%A7%86%E9%A2%91) — 866.8万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-22.md)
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
