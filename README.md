# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-02 18:36**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [马斯克谈外星人为何没来地球](https://s.weibo.com/weibo?q=%23%E9%A9%AC%E6%96%AF%E5%85%8B%E8%B0%88%E5%A4%96%E6%98%9F%E4%BA%BA%E4%B8%BA%E4%BD%95%E6%B2%A1%E6%9D%A5%E5%9C%B0%E7%90%83%23) — 118.4万 · 新
2. [女性心梗的典型症状不是胸痛](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E6%80%A7%E5%BF%83%E6%A2%97%E7%9A%84%E5%85%B8%E5%9E%8B%E7%97%87%E7%8A%B6%E4%B8%8D%E6%98%AF%E8%83%B8%E7%97%9B%23) — 111.9万
3. [张雪峰女儿最新发声](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E9%9B%AA%E5%B3%B0%E5%A5%B3%E5%84%BF%E6%9C%80%E6%96%B0%E5%8F%91%E5%A3%B0%23) — 88.3万 · 新
4. [小姨得亏是干了护士](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E5%A7%A8%E5%BE%97%E4%BA%8F%E6%98%AF%E5%B9%B2%E4%BA%86%E6%8A%A4%E5%A3%AB%23) — 80.1万
5. [中国人的三餐四季正在被世界看见](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E4%BA%BA%E7%9A%84%E4%B8%89%E9%A4%90%E5%9B%9B%E5%AD%A3%E6%AD%A3%E5%9C%A8%E8%A2%AB%E4%B8%96%E7%95%8C%E7%9C%8B%E8%A7%81%23) — 67.7万
6. [中国46项非遗位居世界第一](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD46%E9%A1%B9%E9%9D%9E%E9%81%97%E4%BD%8D%E5%B1%85%E4%B8%96%E7%95%8C%E7%AC%AC%E4%B8%80%23) — 66.5万
7. [后会友期也到了影视寒冬](https://s.weibo.com/weibo?q=%23%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E4%B9%9F%E5%88%B0%E4%BA%86%E5%BD%B1%E8%A7%86%E5%AF%92%E5%86%AC%23) — 44.3万 · 新
8. [工作人员解释乳腺彩超为何配备男医生](https://s.weibo.com/weibo?q=%23%E5%B7%A5%E4%BD%9C%E4%BA%BA%E5%91%98%E8%A7%A3%E9%87%8A%E4%B9%B3%E8%85%BA%E5%BD%A9%E8%B6%85%E4%B8%BA%E4%BD%95%E9%85%8D%E5%A4%87%E7%94%B7%E5%8C%BB%E7%94%9F%23) — 44.2万
9. [巴菲特1600亿美元遗产分配](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B91600%E4%BA%BF%E7%BE%8E%E5%85%83%E9%81%97%E4%BA%A7%E5%88%86%E9%85%8D%23) — 44.1万 · 新
10. [曝Elk未回归BLG原因](https://s.weibo.com/weibo?q=%23%E6%9B%9DElk%E6%9C%AA%E5%9B%9E%E5%BD%92BLG%E5%8E%9F%E5%9B%A0%23) — 43.9万 · 新
11. [巴菲特去世](https://s.weibo.com/weibo?q=%E5%B7%B4%E8%8F%B2%E7%89%B9%E5%8E%BB%E4%B8%96) — 43.7万 · 沸
12. [杉杉来了赶上好时候了](https://s.weibo.com/weibo?q=%23%E6%9D%89%E6%9D%89%E6%9D%A5%E4%BA%86%E8%B5%B6%E4%B8%8A%E5%A5%BD%E6%97%B6%E5%80%99%E4%BA%86%23) — 43.5万 · 剧集
13. [詹姆斯快42了还隔扣](https://s.weibo.com/weibo?q=%23%E8%A9%B9%E5%A7%86%E6%96%AF%E5%BF%AB42%E4%BA%86%E8%BF%98%E9%9A%94%E6%89%A3%23) — 43.3万 · 新
14. [VOGUE主编去优衣库叠穿](https://s.weibo.com/weibo?q=VOGUE%E4%B8%BB%E7%BC%96%E5%8E%BB%E4%BC%98%E8%A1%A3%E5%BA%93%E5%8F%A0%E7%A9%BF) — 43.3万
15. [香港红磡突发名表劫案](https://s.weibo.com/weibo?q=%23%E9%A6%99%E6%B8%AF%E7%BA%A2%E7%A3%A1%E7%AA%81%E5%8F%91%E5%90%8D%E8%A1%A8%E5%8A%AB%E6%A1%88%23) — 43.2万 · 新
16. [巴菲特三个孩子都没走父亲的路](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B9%E4%B8%89%E4%B8%AA%E5%AD%A9%E5%AD%90%E9%83%BD%E6%B2%A1%E8%B5%B0%E7%88%B6%E4%BA%B2%E7%9A%84%E8%B7%AF%23) — 43万 · 新
17. [巴菲特只买过2家中国公司股票](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B9%E5%8F%AA%E4%B9%B0%E8%BF%872%E5%AE%B6%E4%B8%AD%E5%9B%BD%E5%85%AC%E5%8F%B8%E8%82%A1%E7%A5%A8%23) — 42.8万 · 新
18. [王力宏称结婚因不愿放弃孩子](https://s.weibo.com/weibo?q=%E7%8E%8B%E5%8A%9B%E5%AE%8F%E7%A7%B0%E7%BB%93%E5%A9%9A%E5%9B%A0%E4%B8%8D%E6%84%BF%E6%94%BE%E5%BC%83%E5%AD%A9%E5%AD%90) — 42.7万 · 热
19. [巴菲特每天喝5罐可乐](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B9%E6%AF%8F%E5%A4%A9%E5%96%9D5%E7%BD%90%E5%8F%AF%E4%B9%90%23) — 42.5万
20. [哈尔滨一初中2026级新生仅3人](https://s.weibo.com/weibo?q=%23%E5%93%88%E5%B0%94%E6%BB%A8%E4%B8%80%E5%88%9D%E4%B8%AD2026%E7%BA%A7%E6%96%B0%E7%94%9F%E4%BB%853%E4%BA%BA%23) — 42.3万
21. [厉娜联系四人未提许飞](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C%E8%81%94%E7%B3%BB%E5%9B%9B%E4%BA%BA%E6%9C%AA%E6%8F%90%E8%AE%B8%E9%A3%9E) — 42.2万
22. [曝豆瓣要实名了](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E8%B1%86%E7%93%A3%E8%A6%81%E5%AE%9E%E5%90%8D%E4%BA%86%23) — 42.1万 · 新
23. [中央已决定任职省委书记为何还要选举](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%A4%AE%E5%B7%B2%E5%86%B3%E5%AE%9A%E4%BB%BB%E8%81%8C%E7%9C%81%E5%A7%94%E4%B9%A6%E8%AE%B0%E4%B8%BA%E4%BD%95%E8%BF%98%E8%A6%81%E9%80%89%E4%B8%BE%23) — 41.9万 · 新
24. [孙坚发长文夸唐嫣值得被爱](https://s.weibo.com/weibo?q=%E5%AD%99%E5%9D%9A%E5%8F%91%E9%95%BF%E6%96%87%E5%A4%B8%E5%94%90%E5%AB%A3%E5%80%BC%E5%BE%97%E8%A2%AB%E7%88%B1) — 41.8万 · 新
25. [英伟达似乎在与黄仁勋松绑](https://s.weibo.com/weibo?q=%23%E8%8B%B1%E4%BC%9F%E8%BE%BE%E4%BC%BC%E4%B9%8E%E5%9C%A8%E4%B8%8E%E9%BB%84%E4%BB%81%E5%8B%8B%E6%9D%BE%E7%BB%91%23) — 41.6万 · 新
26. [岳雨婷说有副导给她发导演房间号](https://s.weibo.com/weibo?q=%23%E5%B2%B3%E9%9B%A8%E5%A9%B7%E8%AF%B4%E6%9C%89%E5%89%AF%E5%AF%BC%E7%BB%99%E5%A5%B9%E5%8F%91%E5%AF%BC%E6%BC%94%E6%88%BF%E9%97%B4%E5%8F%B7%23) — 41.5万
27. [最后一届巴菲特午餐拍出1.28亿人民币](https://s.weibo.com/weibo?q=%23%E6%9C%80%E5%90%8E%E4%B8%80%E5%B1%8A%E5%B7%B4%E8%8F%B2%E7%89%B9%E5%8D%88%E9%A4%90%E6%8B%8D%E5%87%BA1.28%E4%BA%BF%E4%BA%BA%E6%B0%91%E5%B8%81%23) — 41.1万 · 新
28. [李靓蕾 王力宏](https://s.weibo.com/weibo?q=%E6%9D%8E%E9%9D%93%E8%95%BE+%E7%8E%8B%E5%8A%9B%E5%AE%8F) — 40.7万 · 新
29. [巴菲特曾被曝48年不喝白开水](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B9%E6%9B%BE%E8%A2%AB%E6%9B%9D48%E5%B9%B4%E4%B8%8D%E5%96%9D%E7%99%BD%E5%BC%80%E6%B0%B4%23) — 40.6万
30. [雷克萨斯卖不动了](https://s.weibo.com/weibo?q=%23%E9%9B%B7%E5%85%8B%E8%90%A8%E6%96%AF%E5%8D%96%E4%B8%8D%E5%8A%A8%E4%BA%86%23) — 39.8万
31. [巴菲特称最好投资是两枚婚戒](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B9%E7%A7%B0%E6%9C%80%E5%A5%BD%E6%8A%95%E8%B5%84%E6%98%AF%E4%B8%A4%E6%9E%9A%E5%A9%9A%E6%88%92%23) — 39.4万 · 新
32. [黄景瑜对王楚然秒变温柔](https://s.weibo.com/weibo?q=%23%E9%BB%84%E6%99%AF%E7%91%9C%E5%AF%B9%E7%8E%8B%E6%A5%9A%E7%84%B6%E7%A7%92%E5%8F%98%E6%B8%A9%E6%9F%94%23) — 39万 · 综艺
33. [杉杉来了顾漫没参与](https://s.weibo.com/weibo?q=%E6%9D%89%E6%9D%89%E6%9D%A5%E4%BA%86%E9%A1%BE%E6%BC%AB%E6%B2%A1%E5%8F%82%E4%B8%8E) — 38.5万 · 新
34. [DeepSeek开源昇腾推理代码](https://s.weibo.com/weibo?q=%23DeepSeek%E5%BC%80%E6%BA%90%E6%98%87%E8%85%BE%E6%8E%A8%E7%90%86%E4%BB%A3%E7%A0%81%23) — 38.2万
35. [子女需在巴菲特过世后捐1500亿美元](https://s.weibo.com/weibo?q=%23%E5%AD%90%E5%A5%B3%E9%9C%80%E5%9C%A8%E5%B7%B4%E8%8F%B2%E7%89%B9%E8%BF%87%E4%B8%96%E5%90%8E%E6%8D%901500%E4%BA%BF%E7%BE%8E%E5%85%83%23) — 37.7万
36. [傅如乔退圈](https://s.weibo.com/weibo?q=%23%E5%82%85%E5%A6%82%E4%B9%94%E9%80%80%E5%9C%88%23) — 37.6万
37. [巴菲特午餐成历史](https://s.weibo.com/weibo?q=%23%E5%B7%B4%E8%8F%B2%E7%89%B9%E5%8D%88%E9%A4%90%E6%88%90%E5%8E%86%E5%8F%B2%23) — 37.5万
38. [田曦薇陈昊宇身高反了](https://s.weibo.com/weibo?q=%23%E7%94%B0%E6%9B%A6%E8%96%87%E9%99%88%E6%98%8A%E5%AE%87%E8%BA%AB%E9%AB%98%E5%8F%8D%E4%BA%86%23) — 37.3万 · 综艺
39. [小女儿发现爸爸叫不醒](https://s.weibo.com/weibo?q=%E5%B0%8F%E5%A5%B3%E5%84%BF%E5%8F%91%E7%8E%B0%E7%88%B8%E7%88%B8%E5%8F%AB%E4%B8%8D%E9%86%92) — 36.3万 · 新
40. [武亮喊张雪峰女儿18岁接管公司遭拒](https://s.weibo.com/weibo?q=%23%E6%AD%A6%E4%BA%AE%E5%96%8A%E5%BC%A0%E9%9B%AA%E5%B3%B0%E5%A5%B3%E5%84%BF18%E5%B2%81%E6%8E%A5%E7%AE%A1%E5%85%AC%E5%8F%B8%E9%81%AD%E6%8B%92%23) — 34.2万 · 新
41. [曝厉娜新商务紧急叫停](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%8E%89%E5%A8%9C%E6%96%B0%E5%95%86%E5%8A%A1%E7%B4%A7%E6%80%A5%E5%8F%AB%E5%81%9C%23) — 33.3万
42. [深圳博主四套房全缩水](https://s.weibo.com/weibo?q=%E6%B7%B1%E5%9C%B3%E5%8D%9A%E4%B8%BB%E5%9B%9B%E5%A5%97%E6%88%BF%E5%85%A8%E7%BC%A9%E6%B0%B4) — 30.9万
43. [田小娟辞职歌被批没共鸣](https://s.weibo.com/weibo?q=%E7%94%B0%E5%B0%8F%E5%A8%9F%E8%BE%9E%E8%81%8C%E6%AD%8C%E8%A2%AB%E6%89%B9%E6%B2%A1%E5%85%B1%E9%B8%A3) — 30.6万
44. [官方通报企业盘活烂尾楼后手续被卡](https://s.weibo.com/weibo?q=%23%E5%AE%98%E6%96%B9%E9%80%9A%E6%8A%A5%E4%BC%81%E4%B8%9A%E7%9B%98%E6%B4%BB%E7%83%82%E5%B0%BE%E6%A5%BC%E5%90%8E%E6%89%8B%E7%BB%AD%E8%A2%AB%E5%8D%A1%23) — 28.4万 · 新
45. [初中仅3名新生成绩将稳居年级前三](https://s.weibo.com/weibo?q=%23%E5%88%9D%E4%B8%AD%E4%BB%853%E5%90%8D%E6%96%B0%E7%94%9F%E6%88%90%E7%BB%A9%E5%B0%86%E7%A8%B3%E5%B1%85%E5%B9%B4%E7%BA%A7%E5%89%8D%E4%B8%89%23) — 28.4万
46. [血脂太高腿会出现4种异常](https://s.weibo.com/weibo?q=%23%E8%A1%80%E8%84%82%E5%A4%AA%E9%AB%98%E8%85%BF%E4%BC%9A%E5%87%BA%E7%8E%B04%E7%A7%8D%E5%BC%82%E5%B8%B8%23) — 27.9万
47. [樊振东留洋方式堪称标杆](https://s.weibo.com/weibo?q=%23%E6%A8%8A%E6%8C%AF%E4%B8%9C%E7%95%99%E6%B4%8B%E6%96%B9%E5%BC%8F%E5%A0%AA%E7%A7%B0%E6%A0%87%E6%9D%86%23) — 27万 · 新
48. [曝央视跨年晚会阵容](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%A4%AE%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%99%9A%E4%BC%9A%E9%98%B5%E5%AE%B9%23) — 27万 · 综艺
49. [jayjay yuha](https://s.weibo.com/weibo?q=jayjay+yuha) — 26.9万 · 新
50. [王力宏自曝婚姻真相](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%8A%9B%E5%AE%8F%E8%87%AA%E6%9B%9D%E5%A9%9A%E5%A7%BB%E7%9C%9F%E7%9B%B8%23) — 26.9万 · 新

### 抖音

1. [让世界见识到中餐的厉害](https://www.douyin.com/search/%E8%AE%A9%E4%B8%96%E7%95%8C%E8%A7%81%E8%AF%86%E5%88%B0%E4%B8%AD%E9%A4%90%E7%9A%84%E5%8E%89%E5%AE%B3) — 1217.8万
2. [为这口中国味道打call](https://www.douyin.com/search/%E4%B8%BA%E8%BF%99%E5%8F%A3%E4%B8%AD%E5%9B%BD%E5%91%B3%E9%81%93%E6%89%93call) — 1149.2万
3. [device时隔5年重返Major16强](https://www.douyin.com/search/device%E6%97%B6%E9%9A%945%E5%B9%B4%E9%87%8D%E8%BF%94Major16%E5%BC%BA) — 1148.6万
4. [我国人工智能产业规模迈上新台阶](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E4%BA%BA%E5%B7%A5%E6%99%BA%E8%83%BD%E4%BA%A7%E4%B8%9A%E8%A7%84%E6%A8%A1%E8%BF%88%E4%B8%8A%E6%96%B0%E5%8F%B0%E9%98%B6) — 1069.6万
5. [最好吃的抖音非遗嘉年华来了](https://www.douyin.com/search/%E6%9C%80%E5%A5%BD%E5%90%83%E7%9A%84%E6%8A%96%E9%9F%B3%E9%9D%9E%E9%81%97%E5%98%89%E5%B9%B4%E5%8D%8E%E6%9D%A5%E4%BA%86) — 1055.7万
6. [蛋仔联动干物妹小埋曝光](https://www.douyin.com/search/%E8%9B%8B%E4%BB%94%E8%81%94%E5%8A%A8%E5%B9%B2%E7%89%A9%E5%A6%B9%E5%B0%8F%E5%9F%8B%E6%9B%9D%E5%85%89) — 1001.1万
7. [“股神”巴菲特去世](https://www.douyin.com/search/%E2%80%9C%E8%82%A1%E7%A5%9E%E2%80%9D%E5%B7%B4%E8%8F%B2%E7%89%B9%E5%8E%BB%E4%B8%96) — 969.4万
8. [被泉州提线木偶戏惊艳到了](https://www.douyin.com/search/%E8%A2%AB%E6%B3%89%E5%B7%9E%E6%8F%90%E7%BA%BF%E6%9C%A8%E5%81%B6%E6%88%8F%E6%83%8A%E8%89%B3%E5%88%B0%E4%BA%86) — 917.3万
9. [发展智能经济新形态新趋势](https://www.douyin.com/search/%E5%8F%91%E5%B1%95%E6%99%BA%E8%83%BD%E7%BB%8F%E6%B5%8E%E6%96%B0%E5%BD%A2%E6%80%81%E6%96%B0%E8%B6%8B%E5%8A%BF) — 914.5万
10. [又一年的12月到了](https://www.douyin.com/search/%E5%8F%88%E4%B8%80%E5%B9%B4%E7%9A%8412%E6%9C%88%E5%88%B0%E4%BA%86) — 911.5万
11. [2026旅行最快乐瞬间](https://www.douyin.com/search/2026%E6%97%85%E8%A1%8C%E6%9C%80%E5%BF%AB%E4%B9%90%E7%9E%AC%E9%97%B4) — 864.3万
12. [严苛的训练几乎要了我的命](https://www.douyin.com/search/%E4%B8%A5%E8%8B%9B%E7%9A%84%E8%AE%AD%E7%BB%83%E5%87%A0%E4%B9%8E%E8%A6%81%E4%BA%86%E6%88%91%E7%9A%84%E5%91%BD) — 860万
13. [云南媒婆爿龙求婚成功](https://www.douyin.com/search/%E4%BA%91%E5%8D%97%E5%AA%92%E5%A9%86%E7%88%BF%E9%BE%99%E6%B1%82%E5%A9%9A%E6%88%90%E5%8A%9F) — 855.4万
14. [在新疆的每分每秒都超幸福](https://www.douyin.com/search/%E5%9C%A8%E6%96%B0%E7%96%86%E7%9A%84%E6%AF%8F%E5%88%86%E6%AF%8F%E7%A7%92%E9%83%BD%E8%B6%85%E5%B9%B8%E7%A6%8F) — 840.1万
15. [76人103:97险胜灰熊](https://www.douyin.com/search/76%E4%BA%BA103:97%E9%99%A9%E8%83%9C%E7%81%B0%E7%86%8A) — 807.9万
16. [天使面容女孩患罕见病智力仅1岁](https://www.douyin.com/search/%E5%A4%A9%E4%BD%BF%E9%9D%A2%E5%AE%B9%E5%A5%B3%E5%AD%A9%E6%82%A3%E7%BD%95%E8%A7%81%E7%97%85%E6%99%BA%E5%8A%9B%E4%BB%851%E5%B2%81) — 802.5万
17. [祝贺“中餐”申遗成功](https://www.douyin.com/search/%E7%A5%9D%E8%B4%BA%E2%80%9C%E4%B8%AD%E9%A4%90%E2%80%9D%E7%94%B3%E9%81%97%E6%88%90%E5%8A%9F) — 779.1万
18. [火箭主场险胜猛龙登顶联盟第一](https://www.douyin.com/search/%E7%81%AB%E7%AE%AD%E4%B8%BB%E5%9C%BA%E9%99%A9%E8%83%9C%E7%8C%9B%E9%BE%99%E7%99%BB%E9%A1%B6%E8%81%94%E7%9B%9F%E7%AC%AC%E4%B8%80) — 776.5万
19. [我又懵懵懂懂过了一年](https://www.douyin.com/search/%E6%88%91%E5%8F%88%E6%87%B5%E6%87%B5%E6%87%82%E6%87%82%E8%BF%87%E4%BA%86%E4%B8%80%E5%B9%B4) — 774.4万
20. [英国演员迈克尔凯恩去世](https://www.douyin.com/search/%E8%8B%B1%E5%9B%BD%E6%BC%94%E5%91%98%E8%BF%88%E5%85%8B%E5%B0%94%E5%87%AF%E6%81%A9%E5%8E%BB%E4%B8%96) — 774.2万
21. [王者荣耀王维新皮肤翠染春山](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80%E7%8E%8B%E7%BB%B4%E6%96%B0%E7%9A%AE%E8%82%A4%E7%BF%A0%E6%9F%93%E6%98%A5%E5%B1%B1) — 774.1万
22. [王一博解锁汽水音乐新身份](https://www.douyin.com/search/%E7%8E%8B%E4%B8%80%E5%8D%9A%E8%A7%A3%E9%94%81%E6%B1%BD%E6%B0%B4%E9%9F%B3%E4%B9%90%E6%96%B0%E8%BA%AB%E4%BB%BD) — 774万
23. [巴菲特过世后其子女需捐1500亿](https://www.douyin.com/search/%E5%B7%B4%E8%8F%B2%E7%89%B9%E8%BF%87%E4%B8%96%E5%90%8E%E5%85%B6%E5%AD%90%E5%A5%B3%E9%9C%80%E6%8D%901500%E4%BA%BF) — 773.6万
24. [蓝战非的韩国旅行实话局](https://www.douyin.com/search/%E8%93%9D%E6%88%98%E9%9D%9E%E7%9A%84%E9%9F%A9%E5%9B%BD%E6%97%85%E8%A1%8C%E5%AE%9E%E8%AF%9D%E5%B1%80) — 772.9万
25. [请选择你的入冬穿搭](https://www.douyin.com/search/%E8%AF%B7%E9%80%89%E6%8B%A9%E4%BD%A0%E7%9A%84%E5%85%A5%E5%86%AC%E7%A9%BF%E6%90%AD) — 772.3万
26. [双12还想买买买的我belike](https://www.douyin.com/search/%E5%8F%8C12%E8%BF%98%E6%83%B3%E4%B9%B0%E4%B9%B0%E4%B9%B0%E7%9A%84%E6%88%91belike) — 772.2万
27. [俄军发射40枚导弹空袭乌克兰](https://www.douyin.com/search/%E4%BF%84%E5%86%9B%E5%8F%91%E5%B0%8440%E6%9E%9A%E5%AF%BC%E5%BC%B9%E7%A9%BA%E8%A2%AD%E4%B9%8C%E5%85%8B%E5%85%B0) — 772.1万
28. [U17世界杯国少2:4塞尔维亚](https://www.douyin.com/search/U17%E4%B8%96%E7%95%8C%E6%9D%AF%E5%9B%BD%E5%B0%912:4%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A) — 772万
29. [小张科普视频成国考考题材料](https://www.douyin.com/search/%E5%B0%8F%E5%BC%A0%E7%A7%91%E6%99%AE%E8%A7%86%E9%A2%91%E6%88%90%E5%9B%BD%E8%80%83%E8%80%83%E9%A2%98%E6%9D%90%E6%96%99) — 772万
30. [“中餐”申遗成功](https://www.douyin.com/search/%E2%80%9C%E4%B8%AD%E9%A4%90%E2%80%9D%E7%94%B3%E9%81%97%E6%88%90%E5%8A%9F) — 771.9万
31. [明日方舟莫菲丝新神已至](https://www.douyin.com/search/%E6%98%8E%E6%97%A5%E6%96%B9%E8%88%9F%E8%8E%AB%E8%8F%B2%E4%B8%9D%E6%96%B0%E7%A5%9E%E5%B7%B2%E8%87%B3) — 771.7万
32. [众星现身潮汕体验民俗扛标旗](https://www.douyin.com/search/%E4%BC%97%E6%98%9F%E7%8E%B0%E8%BA%AB%E6%BD%AE%E6%B1%95%E4%BD%93%E9%AA%8C%E6%B0%91%E4%BF%97%E6%89%9B%E6%A0%87%E6%97%97) — 771.6万
33. [固体草莓奶茶挖着吃好上头](https://www.douyin.com/search/%E5%9B%BA%E4%BD%93%E8%8D%89%E8%8E%93%E5%A5%B6%E8%8C%B6%E6%8C%96%E7%9D%80%E5%90%83%E5%A5%BD%E4%B8%8A%E5%A4%B4) — 771.3万
34. [詹姆斯隔扣点燃全场](https://www.douyin.com/search/%E8%A9%B9%E5%A7%86%E6%96%AF%E9%9A%94%E6%89%A3%E7%82%B9%E7%87%83%E5%85%A8%E5%9C%BA) — 771.1万
35. [无畏契约12月3日更新](https://www.douyin.com/search/%E6%97%A0%E7%95%8F%E5%A5%91%E7%BA%A612%E6%9C%883%E6%97%A5%E6%9B%B4%E6%96%B0) — 771万
36. [刘德华上海连开九场演唱会](https://www.douyin.com/search/%E5%88%98%E5%BE%B7%E5%8D%8E%E4%B8%8A%E6%B5%B7%E8%BF%9E%E5%BC%80%E4%B9%9D%E5%9C%BA%E6%BC%94%E5%94%B1%E4%BC%9A) — 770万
37. [虞书欣云初令切换狠人主母人格](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%BA%91%E5%88%9D%E4%BB%A4%E5%88%87%E6%8D%A2%E7%8B%A0%E4%BA%BA%E4%B8%BB%E6%AF%8D%E4%BA%BA%E6%A0%BC) — 769.9万
38. [株洲文旅评论区已经乱成一锅粥](https://www.douyin.com/search/%E6%A0%AA%E6%B4%B2%E6%96%87%E6%97%85%E8%AF%84%E8%AE%BA%E5%8C%BA%E5%B7%B2%E7%BB%8F%E4%B9%B1%E6%88%90%E4%B8%80%E9%94%85%E7%B2%A5) — 768.5万
39. [“湖南石门桔子含致癌物”不实](https://www.douyin.com/search/%E2%80%9C%E6%B9%96%E5%8D%97%E7%9F%B3%E9%97%A8%E6%A1%94%E5%AD%90%E5%90%AB%E8%87%B4%E7%99%8C%E7%89%A9%E2%80%9D%E4%B8%8D%E5%AE%9E) — 768.2万
40. [巩俐首部剧集正式官宣](https://www.douyin.com/search/%E5%B7%A9%E4%BF%90%E9%A6%96%E9%83%A8%E5%89%A7%E9%9B%86%E6%AD%A3%E5%BC%8F%E5%AE%98%E5%AE%A3) — 768.1万
41. [我做表情你配音挑战](https://www.douyin.com/search/%E6%88%91%E5%81%9A%E8%A1%A8%E6%83%85%E4%BD%A0%E9%85%8D%E9%9F%B3%E6%8C%91%E6%88%98) — 767.8万
42. [耐穿耐看的冬日穿搭](https://www.douyin.com/search/%E8%80%90%E7%A9%BF%E8%80%90%E7%9C%8B%E7%9A%84%E5%86%AC%E6%97%A5%E7%A9%BF%E6%90%AD) — 767.7万
43. [用灰雾滤镜开启冷都女模式](https://www.douyin.com/search/%E7%94%A8%E7%81%B0%E9%9B%BE%E6%BB%A4%E9%95%9C%E5%BC%80%E5%90%AF%E5%86%B7%E9%83%BD%E5%A5%B3%E6%A8%A1%E5%BC%8F) — 767.5万
44. [终于等到陈铭生杨昭和好](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E7%AD%89%E5%88%B0%E9%99%88%E9%93%AD%E7%94%9F%E6%9D%A8%E6%98%AD%E5%92%8C%E5%A5%BD) — 767.1万
45. [IVE五周年全员接力亮相](https://www.douyin.com/search/IVE%E4%BA%94%E5%91%A8%E5%B9%B4%E5%85%A8%E5%91%98%E6%8E%A5%E5%8A%9B%E4%BA%AE%E7%9B%B8) — 766.9万
46. [两京十五日12处暗线解析](https://www.douyin.com/search/%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A512%E5%A4%84%E6%9A%97%E7%BA%BF%E8%A7%A3%E6%9E%90) — 766.8万
47. [绝区零三挽昼上线](https://www.douyin.com/search/%E7%BB%9D%E5%8C%BA%E9%9B%B6%E4%B8%89%E6%8C%BD%E6%98%BC%E4%B8%8A%E7%BA%BF) — 766.8万
48. [明星们就这样暴力长开](https://www.douyin.com/search/%E6%98%8E%E6%98%9F%E4%BB%AC%E5%B0%B1%E8%BF%99%E6%A0%B7%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80) — 766.7万
49. [此刻的生活好多修罗场](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E5%A5%BD%E5%A4%9A%E4%BF%AE%E7%BD%97%E5%9C%BA) — 766.6万
50. [这婚盲选出来还结不结](https://www.douyin.com/search/%E8%BF%99%E5%A9%9A%E7%9B%B2%E9%80%89%E5%87%BA%E6%9D%A5%E8%BF%98%E7%BB%93%E4%B8%8D%E7%BB%93) — 766.4万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-02.md)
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
