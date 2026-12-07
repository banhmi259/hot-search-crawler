# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-07 15:00**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [特朗普批准为遇害华人厨师家属发签证](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E6%89%B9%E5%87%86%E4%B8%BA%E9%81%87%E5%AE%B3%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%E5%AE%B6%E5%B1%9E%E5%8F%91%E7%AD%BE%E8%AF%81%23) — 161.6万 · 新
2. [特朗普回应华人厨师被殴打后身亡](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E5%9B%9E%E5%BA%94%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%E8%A2%AB%E6%AE%B4%E6%89%93%E5%90%8E%E8%BA%AB%E4%BA%A1%23) — 120.1万 · 新
3. [女子辞职后发现怀孕仲裁复职被驳](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E8%BE%9E%E8%81%8C%E5%90%8E%E5%8F%91%E7%8E%B0%E6%80%80%E5%AD%95%E4%BB%B2%E8%A3%81%E5%A4%8D%E8%81%8C%E8%A2%AB%E9%A9%B3%23) — 117.3万 · 热
4. [2026中国航展开幕](https://s.weibo.com/weibo?q=%232026%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95%E5%BC%80%E5%B9%95%23) — 117.3万
5. [丞磊只发和王楚然合照引粉丝不满](https://s.weibo.com/weibo?q=%23%E4%B8%9E%E7%A3%8A%E5%8F%AA%E5%8F%91%E5%92%8C%E7%8E%8B%E6%A5%9A%E7%84%B6%E5%90%88%E7%85%A7%E5%BC%95%E7%B2%89%E4%B8%9D%E4%B8%8D%E6%BB%A1%23) — 115.2万 · 新
6. [优衣库回应VOGUE穿搭挑战争议](https://s.weibo.com/weibo?q=%23%E4%BC%98%E8%A1%A3%E5%BA%93%E5%9B%9E%E5%BA%94VOGUE%E7%A9%BF%E6%90%AD%E6%8C%91%E6%88%98%E4%BA%89%E8%AE%AE%23) — 98.9万 · 热
7. [大雪节气氛围感拉满](https://s.weibo.com/weibo?q=%23%E5%A4%A7%E9%9B%AA%E8%8A%82%E6%B0%94%E6%B0%9B%E5%9B%B4%E6%84%9F%E6%8B%89%E6%BB%A1%23) — 91.8万 · 新
8. [女子被捂死扔下楼男友从无罪改判死缓](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E8%A2%AB%E6%8D%82%E6%AD%BB%E6%89%94%E4%B8%8B%E6%A5%BC%E7%94%B7%E5%8F%8B%E4%BB%8E%E6%97%A0%E7%BD%AA%E6%94%B9%E5%88%A4%E6%AD%BB%E7%BC%93%23) — 90.3万 · 热
9. [大G一年跌5到80万](https://s.weibo.com/weibo?q=%E5%A4%A7G%E4%B8%80%E5%B9%B4%E8%B7%8C5%E5%88%B080%E4%B8%87) — 82.5万
10. [年前出考研成绩](https://s.weibo.com/weibo?q=%E5%B9%B4%E5%89%8D%E5%87%BA%E8%80%83%E7%A0%94%E6%88%90%E7%BB%A9) — 82万
11. [大雪](https://s.weibo.com/weibo?q=%E5%A4%A7%E9%9B%AA) — 79.3万 · 沸
12. [陈赫录制五哈第七次受伤](https://s.weibo.com/weibo?q=%23%E9%99%88%E8%B5%AB%E5%BD%95%E5%88%B6%E4%BA%94%E5%93%88%E7%AC%AC%E4%B8%83%E6%AC%A1%E5%8F%97%E4%BC%A4%23) — 70.9万 · 新
13. [比特币](https://s.weibo.com/weibo?q=%E6%AF%94%E7%89%B9%E5%B8%81) — 62.3万 · 新
14. [王牌10阵容](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E7%89%8C10%E9%98%B5%E5%AE%B9%23) — 50.1万 · 新
15. [分析研究2027年经济工作](https://s.weibo.com/weibo?q=%23%E5%88%86%E6%9E%90%E7%A0%94%E7%A9%B62027%E5%B9%B4%E7%BB%8F%E6%B5%8E%E5%B7%A5%E4%BD%9C%23) — 50万 · 新
16. [赵丽颖试岗经纪人私自加问题](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E8%AF%95%E5%B2%97%E7%BB%8F%E7%BA%AA%E4%BA%BA%E7%A7%81%E8%87%AA%E5%8A%A0%E9%97%AE%E9%A2%98%23) — 49.7万 · 新
17. [众星为纽约遇害华人厨师发声](https://s.weibo.com/weibo?q=%23%E4%BC%97%E6%98%9F%E4%B8%BA%E7%BA%BD%E7%BA%A6%E9%81%87%E5%AE%B3%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%E5%8F%91%E5%A3%B0%23) — 49.5万 · 新
18. [退婚未退20万彩礼女方称订婚时17岁](https://s.weibo.com/weibo?q=%23%E9%80%80%E5%A9%9A%E6%9C%AA%E9%80%8020%E4%B8%87%E5%BD%A9%E7%A4%BC%E5%A5%B3%E6%96%B9%E7%A7%B0%E8%AE%A2%E5%A9%9A%E6%97%B617%E5%B2%81%23) — 49.4万
19. [一名中国公民在纽约遇袭身亡](https://s.weibo.com/weibo?q=%23%E4%B8%80%E5%90%8D%E4%B8%AD%E5%9B%BD%E5%85%AC%E6%B0%91%E5%9C%A8%E7%BA%BD%E7%BA%A6%E9%81%87%E8%A2%AD%E8%BA%AB%E4%BA%A1%23) — 49.2万 · 新
20. [试飞员牺牲前的录音让人心碎](https://s.weibo.com/weibo?q=%23%E8%AF%95%E9%A3%9E%E5%91%98%E7%89%BA%E7%89%B2%E5%89%8D%E7%9A%84%E5%BD%95%E9%9F%B3%E8%AE%A9%E4%BA%BA%E5%BF%83%E7%A2%8E%23) — 47.5万 · 新
21. [赘婿出冠名权娶上亿千金](https://s.weibo.com/weibo?q=%E8%B5%98%E5%A9%BF%E5%87%BA%E5%86%A0%E5%90%8D%E6%9D%83%E5%A8%B6%E4%B8%8A%E4%BA%BF%E5%8D%83%E9%87%91) — 45.6万 · 热
22. [微信最后七分钱换支付宝一毛](https://s.weibo.com/weibo?q=%E5%BE%AE%E4%BF%A1%E6%9C%80%E5%90%8E%E4%B8%83%E5%88%86%E9%92%B1%E6%8D%A2%E6%94%AF%E4%BB%98%E5%AE%9D%E4%B8%80%E6%AF%9B) — 39.9万
23. [赵丽颖现在的经纪人是闺蜜刘珂](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E7%8E%B0%E5%9C%A8%E7%9A%84%E7%BB%8F%E7%BA%AA%E4%BA%BA%E6%98%AF%E9%97%BA%E8%9C%9C%E5%88%98%E7%8F%82%23) — 39万 · 新
24. [曝后会友期第二季选人](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E7%AC%AC%E4%BA%8C%E5%AD%A3%E9%80%89%E4%BA%BA%23) — 38.3万 · 综艺
25. [沙特球员一脚踢飞老鼠染红](https://s.weibo.com/weibo?q=%23%E6%B2%99%E7%89%B9%E7%90%83%E5%91%98%E4%B8%80%E8%84%9A%E8%B8%A2%E9%A3%9E%E8%80%81%E9%BC%A0%E6%9F%93%E7%BA%A2%23) — 36.9万 · 新
26. [江西萍乡一烟花爆竹厂发生爆炸](https://s.weibo.com/weibo?q=%23%E6%B1%9F%E8%A5%BF%E8%90%8D%E4%B9%A1%E4%B8%80%E7%83%9F%E8%8A%B1%E7%88%86%E7%AB%B9%E5%8E%82%E5%8F%91%E7%94%9F%E7%88%86%E7%82%B8%23) — 36.8万 · 新
27. [遇害厨师75岁母亲11岁儿子仍在中国](https://s.weibo.com/weibo?q=%E9%81%87%E5%AE%B3%E5%8E%A8%E5%B8%8875%E5%B2%81%E6%AF%8D%E4%BA%B211%E5%B2%81%E5%84%BF%E5%AD%90%E4%BB%8D%E5%9C%A8%E4%B8%AD%E5%9B%BD) — 36.6万 · 新
28. [韩真真直播疑内涵许飞](https://s.weibo.com/weibo?q=%E9%9F%A9%E7%9C%9F%E7%9C%9F%E7%9B%B4%E6%92%AD%E7%96%91%E5%86%85%E6%B6%B5%E8%AE%B8%E9%A3%9E) — 35.8万 · 新
29. [内娱哪个演员经历过三连爆](https://s.weibo.com/weibo?q=%23%E5%86%85%E5%A8%B1%E5%93%AA%E4%B8%AA%E6%BC%94%E5%91%98%E7%BB%8F%E5%8E%86%E8%BF%87%E4%B8%89%E8%BF%9E%E7%88%86%23) — 35.5万 · 新
30. [国家队入市不是为了赚钱](https://s.weibo.com/weibo?q=%E5%9B%BD%E5%AE%B6%E9%98%9F%E5%85%A5%E5%B8%82%E4%B8%8D%E6%98%AF%E4%B8%BA%E4%BA%86%E8%B5%9A%E9%92%B1) — 35.3万
31. [领衔主演范丞丞友情主演蒋勤勤](https://s.weibo.com/weibo?q=%23%E9%A2%86%E8%A1%94%E4%B8%BB%E6%BC%94%E8%8C%83%E4%B8%9E%E4%B8%9E%E5%8F%8B%E6%83%85%E4%B8%BB%E6%BC%94%E8%92%8B%E5%8B%A4%E5%8B%A4%23) — 34.8万 · 新
32. [赵丽颖当年被问儿子暖还是羊绒暖](https://s.weibo.com/weibo?q=%E8%B5%B5%E4%B8%BD%E9%A2%96%E5%BD%93%E5%B9%B4%E8%A2%AB%E9%97%AE%E5%84%BF%E5%AD%90%E6%9A%96%E8%BF%98%E6%98%AF%E7%BE%8A%E7%BB%92%E6%9A%96) — 34.4万 · 热
33. [陆毅女儿口碑](https://s.weibo.com/weibo?q=%23%E9%99%86%E6%AF%85%E5%A5%B3%E5%84%BF%E5%8F%A3%E7%A2%91%23) — 34.1万
34. [浪琴高层 换人](https://s.weibo.com/weibo?q=%E6%B5%AA%E7%90%B4%E9%AB%98%E5%B1%82+%E6%8D%A2%E4%BA%BA) — 33.9万
35. [北京大雪隧道连环事故](https://s.weibo.com/weibo?q=%E5%8C%97%E4%BA%AC%E5%A4%A7%E9%9B%AA%E9%9A%A7%E9%81%93%E8%BF%9E%E7%8E%AF%E4%BA%8B%E6%95%85) — 33.6万 · 新
36. [长鑫存储HBM3e量产](https://s.weibo.com/weibo?q=%23%E9%95%BF%E9%91%AB%E5%AD%98%E5%82%A8HBM3e%E9%87%8F%E4%BA%A7%23) — 33.3万
37. [34岁炒币爆仓200万归零](https://s.weibo.com/weibo?q=34%E5%B2%81%E7%82%92%E5%B8%81%E7%88%86%E4%BB%93200%E4%B8%87%E5%BD%92%E9%9B%B6) — 33.1万
38. [孙燕姿下次巡演不知道又是多少年后](https://s.weibo.com/weibo?q=%23%E5%AD%99%E7%87%95%E5%A7%BF%E4%B8%8B%E6%AC%A1%E5%B7%A1%E6%BC%94%E4%B8%8D%E7%9F%A5%E9%81%93%E5%8F%88%E6%98%AF%E5%A4%9A%E5%B0%91%E5%B9%B4%E5%90%8E%23) — 32.6万 · 新
39. [魏哲鸣 加戏](https://s.weibo.com/weibo?q=%E9%AD%8F%E5%93%B2%E9%B8%A3+%E5%8A%A0%E6%88%8F) — 32.1万
40. [现在就出发芒果的后会友期收视率](https://s.weibo.com/weibo?q=%E7%8E%B0%E5%9C%A8%E5%B0%B1%E5%87%BA%E5%8F%91%E8%8A%92%E6%9E%9C%E7%9A%84%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E6%94%B6%E8%A7%86%E7%8E%87) — 31.9万 · 综艺
41. [美股](https://s.weibo.com/weibo?q=%E7%BE%8E%E8%82%A1) — 31.8万 · 新
42. [A股](https://s.weibo.com/weibo?q=A%E8%82%A1) — 30.5万
43. [刘宇宁谈三巡计划](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%AE%87%E5%AE%81%E8%B0%88%E4%B8%89%E5%B7%A1%E8%AE%A1%E5%88%92%23) — 30.5万 · 新
44. [浪琴 公关能力](https://s.weibo.com/weibo?q=%E6%B5%AA%E7%90%B4+%E5%85%AC%E5%85%B3%E8%83%BD%E5%8A%9B) — 30.4万
45. [退婚未退彩礼女孩称抑郁症加重](https://s.weibo.com/weibo?q=%23%E9%80%80%E5%A9%9A%E6%9C%AA%E9%80%80%E5%BD%A9%E7%A4%BC%E5%A5%B3%E5%AD%A9%E7%A7%B0%E6%8A%91%E9%83%81%E7%97%87%E5%8A%A0%E9%87%8D%23) — 30.3万 · 新
46. [国产剧最想让小三上位的一集](https://s.weibo.com/weibo?q=%23%E5%9B%BD%E4%BA%A7%E5%89%A7%E6%9C%80%E6%83%B3%E8%AE%A9%E5%B0%8F%E4%B8%89%E4%B8%8A%E4%BD%8D%E7%9A%84%E4%B8%80%E9%9B%86%23) — 29.3万 · 新
47. [萍乡花炮企业负责人爆炸中受伤](https://s.weibo.com/weibo?q=%23%E8%90%8D%E4%B9%A1%E8%8A%B1%E7%82%AE%E4%BC%81%E4%B8%9A%E8%B4%9F%E8%B4%A3%E4%BA%BA%E7%88%86%E7%82%B8%E4%B8%AD%E5%8F%97%E4%BC%A4%23) — 29.2万 · 新
48. [吃播 假吃](https://s.weibo.com/weibo?q=%E5%90%83%E6%92%AD+%E5%81%87%E5%90%83) — 29.1万
49. [薛记炒货19.8元苹果糖日销数百杯](https://s.weibo.com/weibo?q=%23%E8%96%9B%E8%AE%B0%E7%82%92%E8%B4%A719.8%E5%85%83%E8%8B%B9%E6%9E%9C%E7%B3%96%E6%97%A5%E9%94%80%E6%95%B0%E7%99%BE%E6%9D%AF%23) — 29.1万 · 新
50. [曝上海男篮已裁掉拉塞尔](https://s.weibo.com/weibo?q=%E6%9B%9D%E4%B8%8A%E6%B5%B7%E7%94%B7%E7%AF%AE%E5%B7%B2%E8%A3%81%E6%8E%89%E6%8B%89%E5%A1%9E%E5%B0%94) — 28.3万

### 抖音

1. [特朗普回应华人厨师被殴身亡](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E5%9B%9E%E5%BA%94%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88%E8%A2%AB%E6%AE%B4%E8%BA%AB%E4%BA%A1) — 1210.6万
2. [美股12月7日启动23小时交易](https://www.douyin.com/search/%E7%BE%8E%E8%82%A112%E6%9C%887%E6%97%A5%E5%90%AF%E5%8A%A823%E5%B0%8F%E6%97%B6%E4%BA%A4%E6%98%93) — 1210.6万
3. [吴宜泽成首位00后斯诺克世界第一](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD%E6%88%90%E9%A6%96%E4%BD%8D00%E5%90%8E%E6%96%AF%E8%AF%BA%E5%85%8B%E4%B8%96%E7%95%8C%E7%AC%AC%E4%B8%80) — 1210.1万
4. [今日大雪](https://www.douyin.com/search/%E4%BB%8A%E6%97%A5%E5%A4%A7%E9%9B%AA) — 1209.4万
5. [吴宜泽获斯诺克英锦赛亚军](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD%E8%8E%B7%E6%96%AF%E8%AF%BA%E5%85%8B%E8%8B%B1%E9%94%A6%E8%B5%9B%E4%BA%9A%E5%86%9B) — 1209万
6. [多款国产新装备在航展首秀](https://www.douyin.com/search/%E5%A4%9A%E6%AC%BE%E5%9B%BD%E4%BA%A7%E6%96%B0%E8%A3%85%E5%A4%87%E5%9C%A8%E8%88%AA%E5%B1%95%E9%A6%96%E7%A7%80) — 1200.1万
7. [马竞5:6贝蒂斯](https://www.douyin.com/search/%E9%A9%AC%E7%AB%9E5:6%E8%B4%9D%E8%92%82%E6%96%AF) — 1188.9万
8. [大同古城落雪氛围感拉满](https://www.douyin.com/search/%E5%A4%A7%E5%90%8C%E5%8F%A4%E5%9F%8E%E8%90%BD%E9%9B%AA%E6%B0%9B%E5%9B%B4%E6%84%9F%E6%8B%89%E6%BB%A1) — 1153.3万
9. [中国海上风电占全球一半以上](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E6%B5%B7%E4%B8%8A%E9%A3%8E%E7%94%B5%E5%8D%A0%E5%85%A8%E7%90%83%E4%B8%80%E5%8D%8A%E4%BB%A5%E4%B8%8A) — 1149.3万
10. [纽约数千人集会悼念遇袭华人厨师](https://www.douyin.com/search/%E7%BA%BD%E7%BA%A6%E6%95%B0%E5%8D%83%E4%BA%BA%E9%9B%86%E4%BC%9A%E6%82%BC%E5%BF%B5%E9%81%87%E8%A2%AD%E5%8D%8E%E4%BA%BA%E5%8E%A8%E5%B8%88) — 1143.5万
11. [马航MH370失联12年后重启搜寻](https://www.douyin.com/search/%E9%A9%AC%E8%88%AAMH370%E5%A4%B1%E8%81%9412%E5%B9%B4%E5%90%8E%E9%87%8D%E5%90%AF%E6%90%9C%E5%AF%BB) — 1078万
12. [用破古西坡哟打开冬日穿搭](https://www.douyin.com/search/%E7%94%A8%E7%A0%B4%E5%8F%A4%E8%A5%BF%E5%9D%A1%E5%93%9F%E6%89%93%E5%BC%80%E5%86%AC%E6%97%A5%E7%A9%BF%E6%90%AD) — 1071万
13. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 1054.6万
14. [上海男篮裁掉拉塞尔](https://www.douyin.com/search/%E4%B8%8A%E6%B5%B7%E7%94%B7%E7%AF%AE%E8%A3%81%E6%8E%89%E6%8B%89%E5%A1%9E%E5%B0%94) — 1048.8万
15. [环球影城下雪秒变霍格沃茨](https://www.douyin.com/search/%E7%8E%AF%E7%90%83%E5%BD%B1%E5%9F%8E%E4%B8%8B%E9%9B%AA%E7%A7%92%E5%8F%98%E9%9C%8D%E6%A0%BC%E6%B2%83%E8%8C%A8) — 955.2万
16. [混团世界杯国乒力克日本夺冠](https://www.douyin.com/search/%E6%B7%B7%E5%9B%A2%E4%B8%96%E7%95%8C%E6%9D%AF%E5%9B%BD%E4%B9%92%E5%8A%9B%E5%85%8B%E6%97%A5%E6%9C%AC%E5%A4%BA%E5%86%A0) — 954.2万
17. [王楚钦2:1战胜张本智和](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A62:1%E6%88%98%E8%83%9C%E5%BC%A0%E6%9C%AC%E6%99%BA%E5%92%8C) — 951.4万
18. [上海海港夺队史第2座足协杯冠军](https://www.douyin.com/search/%E4%B8%8A%E6%B5%B7%E6%B5%B7%E6%B8%AF%E5%A4%BA%E9%98%9F%E5%8F%B2%E7%AC%AC2%E5%BA%A7%E8%B6%B3%E5%8D%8F%E6%9D%AF%E5%86%A0%E5%86%9B) — 948.6万
19. [初雪自动触发铜锅涮肉](https://www.douyin.com/search/%E5%88%9D%E9%9B%AA%E8%87%AA%E5%8A%A8%E8%A7%A6%E5%8F%91%E9%93%9C%E9%94%85%E6%B6%AE%E8%82%89) — 945.7万
20. [AG卫冕2026CFS冠军](https://www.douyin.com/search/AG%E5%8D%AB%E5%86%952026CFS%E5%86%A0%E5%86%9B) — 939.1万
21. [有一种美叫故宫雪](https://www.douyin.com/search/%E6%9C%89%E4%B8%80%E7%A7%8D%E7%BE%8E%E5%8F%AB%E6%95%85%E5%AE%AB%E9%9B%AA) — 938万
22. [绿龙战胜MOUZ](https://www.douyin.com/search/%E7%BB%BF%E9%BE%99%E6%88%98%E8%83%9CMOUZ) — 933.9万
23. [交换北京雪景神图](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E5%8C%97%E4%BA%AC%E9%9B%AA%E6%99%AF%E7%A5%9E%E5%9B%BE) — 930.2万
24. [雪中悍刀行动画定档](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E5%AE%9A%E6%A1%A3) — 919.6万
25. [江西萍乡一烟花爆竹厂发生爆炸](https://www.douyin.com/search/%E6%B1%9F%E8%A5%BF%E8%90%8D%E4%B9%A1%E4%B8%80%E7%83%9F%E8%8A%B1%E7%88%86%E7%AB%B9%E5%8E%82%E5%8F%91%E7%94%9F%E7%88%86%E7%82%B8) — 917.9万
26. [火影主播陷“开挂”罗生门](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E4%B8%BB%E6%92%AD%E9%99%B7%E2%80%9C%E5%BC%80%E6%8C%82%E2%80%9D%E7%BD%97%E7%94%9F%E9%97%A8) — 914.5万
27. [湖人117:113险胜雷霆](https://www.douyin.com/search/%E6%B9%96%E4%BA%BA117:113%E9%99%A9%E8%83%9C%E9%9B%B7%E9%9C%86) — 914.2万
28. [阿莫西林是“万能消炎药”吗](https://www.douyin.com/search/%E9%98%BF%E8%8E%AB%E8%A5%BF%E6%9E%97%E6%98%AF%E2%80%9C%E4%B8%87%E8%83%BD%E6%B6%88%E7%82%8E%E8%8D%AF%E2%80%9D%E5%90%97) — 913.5万
29. [浪琴表向赵丽颖致歉](https://www.douyin.com/search/%E6%B5%AA%E7%90%B4%E8%A1%A8%E5%90%91%E8%B5%B5%E4%B8%BD%E9%A2%96%E8%87%B4%E6%AD%89) — 913.3万
30. [全景沉浸式看中国航展](https://www.douyin.com/search/%E5%85%A8%E6%99%AF%E6%B2%89%E6%B5%B8%E5%BC%8F%E7%9C%8B%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 912.1万
31. [四川舰即将加入人民海军战斗序列](https://www.douyin.com/search/%E5%9B%9B%E5%B7%9D%E8%88%B0%E5%8D%B3%E5%B0%86%E5%8A%A0%E5%85%A5%E4%BA%BA%E6%B0%91%E6%B5%B7%E5%86%9B%E6%88%98%E6%96%97%E5%BA%8F%E5%88%97) — 912.1万
32. [美股正式启动23小时交易](https://www.douyin.com/search/%E7%BE%8E%E8%82%A1%E6%AD%A3%E5%BC%8F%E5%90%AF%E5%8A%A823%E5%B0%8F%E6%97%B6%E4%BA%A4%E6%98%93) — 905.9万
33. [一代人有一代人的电子手办](https://www.douyin.com/search/%E4%B8%80%E4%BB%A3%E4%BA%BA%E6%9C%89%E4%B8%80%E4%BB%A3%E4%BA%BA%E7%9A%84%E7%94%B5%E5%AD%90%E6%89%8B%E5%8A%9E) — 892.5万
34. [马拉松选手向志愿者喷吐口水被罚](https://www.douyin.com/search/%E9%A9%AC%E6%8B%89%E6%9D%BE%E9%80%89%E6%89%8B%E5%90%91%E5%BF%97%E6%84%BF%E8%80%85%E5%96%B7%E5%90%90%E5%8F%A3%E6%B0%B4%E8%A2%AB%E7%BD%9A) — 887万
35. [火箭主场121:110战胜太阳](https://www.douyin.com/search/%E7%81%AB%E7%AE%AD%E4%B8%BB%E5%9C%BA121:110%E6%88%98%E8%83%9C%E5%A4%AA%E9%98%B3) — 886.9万
36. [终于等到李荣浩版我不难过](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E7%AD%89%E5%88%B0%E6%9D%8E%E8%8D%A3%E6%B5%A9%E7%89%88%E6%88%91%E4%B8%8D%E9%9A%BE%E8%BF%87) — 883.2万
37. [程鑫凯100:58战胜尼克杨](https://www.douyin.com/search/%E7%A8%8B%E9%91%AB%E5%87%AF100:58%E6%88%98%E8%83%9C%E5%B0%BC%E5%85%8B%E6%9D%A8) — 864.1万
38. [国乒夺冠后集体打包熊猫玩偶](https://www.douyin.com/search/%E5%9B%BD%E4%B9%92%E5%A4%BA%E5%86%A0%E5%90%8E%E9%9B%86%E4%BD%93%E6%89%93%E5%8C%85%E7%86%8A%E7%8C%AB%E7%8E%A9%E5%81%B6) — 862.2万
39. [甲亢哥用中文宣布上海直播计划](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E7%94%A8%E4%B8%AD%E6%96%87%E5%AE%A3%E5%B8%83%E4%B8%8A%E6%B5%B7%E7%9B%B4%E6%92%AD%E8%AE%A1%E5%88%92) — 833.2万
40. [初雪这天当然要跳初雪](https://www.douyin.com/search/%E5%88%9D%E9%9B%AA%E8%BF%99%E5%A4%A9%E5%BD%93%E7%84%B6%E8%A6%81%E8%B7%B3%E5%88%9D%E9%9B%AA) — 821.3万
41. [沈阳一夜积雪超12厘米](https://www.douyin.com/search/%E6%B2%88%E9%98%B3%E4%B8%80%E5%A4%9C%E7%A7%AF%E9%9B%AA%E8%B6%8512%E5%8E%98%E7%B1%B3) — 804.4万
42. [热刺1:1阿森纳](https://www.douyin.com/search/%E7%83%AD%E5%88%BA1:1%E9%98%BF%E6%A3%AE%E7%BA%B3) — 797.5万
43. [必须找个图配金志文的硬曲小熊](https://www.douyin.com/search/%E5%BF%85%E9%A1%BB%E6%89%BE%E4%B8%AA%E5%9B%BE%E9%85%8D%E9%87%91%E5%BF%97%E6%96%87%E7%9A%84%E7%A1%AC%E6%9B%B2%E5%B0%8F%E7%86%8A) — 796.1万
44. [魔术力克骑士豪取四连胜](https://www.douyin.com/search/%E9%AD%94%E6%9C%AF%E5%8A%9B%E5%85%8B%E9%AA%91%E5%A3%AB%E8%B1%AA%E5%8F%96%E5%9B%9B%E8%BF%9E%E8%83%9C) — 795.1万
45. [当我把年轻人的大集搬进村里](https://www.douyin.com/search/%E5%BD%93%E6%88%91%E6%8A%8A%E5%B9%B4%E8%BD%BB%E4%BA%BA%E7%9A%84%E5%A4%A7%E9%9B%86%E6%90%AC%E8%BF%9B%E6%9D%91%E9%87%8C) — 783万
46. [叮铃铃一响硬照出场](https://www.douyin.com/search/%E5%8F%AE%E9%93%83%E9%93%83%E4%B8%80%E5%93%8D%E7%A1%AC%E7%85%A7%E5%87%BA%E5%9C%BA) — 782万
47. [女明星神图单发系列好养眼](https://www.douyin.com/search/%E5%A5%B3%E6%98%8E%E6%98%9F%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91%E7%B3%BB%E5%88%97%E5%A5%BD%E5%85%BB%E7%9C%BC) — 782万
48. [喜人初雪cha](https://www.douyin.com/search/%E5%96%9C%E4%BA%BA%E5%88%9D%E9%9B%AAcha) — 781.8万
49. [老四又整上“疯狂”新综艺了](https://www.douyin.com/search/%E8%80%81%E5%9B%9B%E5%8F%88%E6%95%B4%E4%B8%8A%E2%80%9C%E7%96%AF%E7%8B%82%E2%80%9D%E6%96%B0%E7%BB%BC%E8%89%BA%E4%BA%86) — 781.8万
50. [白鹿就这样暴力长开](https://www.douyin.com/search/%E7%99%BD%E9%B9%BF%E5%B0%B1%E8%BF%99%E6%A0%B7%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80) — 781.3万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-07.md)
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
