# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-01 11:58**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [小米汽车](https://s.weibo.com/weibo?q=%E5%B0%8F%E7%B1%B3%E6%B1%BD%E8%BD%A6) — 124.6万
2. [白小纯去新疆做公益了](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%8E%BB%E6%96%B0%E7%96%86%E5%81%9A%E5%85%AC%E7%9B%8A%E4%BA%86%23) — 90.3万 · 新
3. [迪卡侬回应男女同款不同价](https://s.weibo.com/weibo?q=%23%E8%BF%AA%E5%8D%A1%E4%BE%AC%E5%9B%9E%E5%BA%94%E7%94%B7%E5%A5%B3%E5%90%8C%E6%AC%BE%E4%B8%8D%E5%90%8C%E4%BB%B7%23) — 87.3万
4. [第21届非遗大会开幕](https://s.weibo.com/weibo?q=%23%E7%AC%AC21%E5%B1%8A%E9%9D%9E%E9%81%97%E5%A4%A7%E4%BC%9A%E5%BC%80%E5%B9%95%23) — 71.2万 · 新
5. [丁俊晖6比5逆转卡特晋级16强](https://s.weibo.com/weibo?q=%E4%B8%81%E4%BF%8A%E6%99%966%E6%AF%945%E9%80%86%E8%BD%AC%E5%8D%A1%E7%89%B9%E6%99%8B%E7%BA%A716%E5%BC%BA) — 65.7万 · 新
6. [非遗大会首次在中国举办](https://s.weibo.com/weibo?q=%23%E9%9D%9E%E9%81%97%E5%A4%A7%E4%BC%9A%E9%A6%96%E6%AC%A1%E5%9C%A8%E4%B8%AD%E5%9B%BD%E4%B8%BE%E5%8A%9E%23) — 60.5万
7. [医院回应孩子没生殖器产检无异常](https://s.weibo.com/weibo?q=%23%E5%8C%BB%E9%99%A2%E5%9B%9E%E5%BA%94%E5%AD%A9%E5%AD%90%E6%B2%A1%E7%94%9F%E6%AE%96%E5%99%A8%E4%BA%A7%E6%A3%80%E6%97%A0%E5%BC%82%E5%B8%B8%23) — 59.6万
8. [12名师范生入职三月等来一句不能聘](https://s.weibo.com/weibo?q=%2312%E5%90%8D%E5%B8%88%E8%8C%83%E7%94%9F%E5%85%A5%E8%81%8C%E4%B8%89%E6%9C%88%E7%AD%89%E6%9D%A5%E4%B8%80%E5%8F%A5%E4%B8%8D%E8%83%BD%E8%81%98%23) — 59.4万 · 新
9. [于东来与女子酒吧热舞引争议](https://s.weibo.com/weibo?q=%23%E4%BA%8E%E4%B8%9C%E6%9D%A5%E4%B8%8E%E5%A5%B3%E5%AD%90%E9%85%92%E5%90%A7%E7%83%AD%E8%88%9E%E5%BC%95%E4%BA%89%E8%AE%AE%23) — 59.3万 · 新
10. [导演说朱瞻基除了成毅还能是谁](https://s.weibo.com/weibo?q=%23%E5%AF%BC%E6%BC%94%E8%AF%B4%E6%9C%B1%E7%9E%BB%E5%9F%BA%E9%99%A4%E4%BA%86%E6%88%90%E6%AF%85%E8%BF%98%E8%83%BD%E6%98%AF%E8%B0%81%23) — 59.3万 · 热
11. [2027年四大卫视跨年阵容合集](https://s.weibo.com/weibo?q=%232027%E5%B9%B4%E5%9B%9B%E5%A4%A7%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4%E9%98%B5%E5%AE%B9%E5%90%88%E9%9B%86%23) — 57.2万
12. [孙颖莎11比0后笑了](https://s.weibo.com/weibo?q=%E5%AD%99%E9%A2%96%E8%8E%8E11%E6%AF%940%E5%90%8E%E7%AC%91%E4%BA%86) — 56.8万
13. [2026尖叫之夜阵容持续官宣](https://s.weibo.com/weibo?q=%232026%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E9%98%B5%E5%AE%B9%E6%8C%81%E7%BB%AD%E5%AE%98%E5%AE%A3%23) — 56.2万 · 新
14. [星光大赏确认出席的明星](https://s.weibo.com/weibo?q=%23%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F%E7%A1%AE%E8%AE%A4%E5%87%BA%E5%B8%AD%E7%9A%84%E6%98%8E%E6%98%9F%23) — 55.3万 · 盛典
15. [现在黄渤等顶级演员也接不到戏了](https://s.weibo.com/weibo?q=%23%E7%8E%B0%E5%9C%A8%E9%BB%84%E6%B8%A4%E7%AD%89%E9%A1%B6%E7%BA%A7%E6%BC%94%E5%91%98%E4%B9%9F%E6%8E%A5%E4%B8%8D%E5%88%B0%E6%88%8F%E4%BA%86%23) — 54.3万 · 新
16. [曝姚琛和女友聊天记录](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%A7%9A%E7%90%9B%E5%92%8C%E5%A5%B3%E5%8F%8B%E8%81%8A%E5%A4%A9%E8%AE%B0%E5%BD%95%23) — 52.9万 · 新
17. [孩子没生殖器产检无异常母亲发声](https://s.weibo.com/weibo?q=%23%E5%AD%A9%E5%AD%90%E6%B2%A1%E7%94%9F%E6%AE%96%E5%99%A8%E4%BA%A7%E6%A3%80%E6%97%A0%E5%BC%82%E5%B8%B8%E6%AF%8D%E4%BA%B2%E5%8F%91%E5%A3%B0%23) — 52.3万 · 热
18. [越来越多人站厉娜了](https://s.weibo.com/weibo?q=%23%E8%B6%8A%E6%9D%A5%E8%B6%8A%E5%A4%9A%E4%BA%BA%E7%AB%99%E5%8E%89%E5%A8%9C%E4%BA%86%23) — 48.4万 · 热
19. [小米YU7GT涨价](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E7%B1%B3YU7GT%E6%B6%A8%E4%BB%B7%23) — 46.1万 · 新
20. [孙颖莎零封苏籽童](https://s.weibo.com/weibo?q=%E5%AD%99%E9%A2%96%E8%8E%8E%E9%9B%B6%E5%B0%81%E8%8B%8F%E7%B1%BD%E7%AB%A5) — 40.8万
21. [腿式机器人出口管制](https://s.weibo.com/weibo?q=%E8%85%BF%E5%BC%8F%E6%9C%BA%E5%99%A8%E4%BA%BA%E5%87%BA%E5%8F%A3%E7%AE%A1%E5%88%B6) — 39.6万
22. [星光大赏 阵容](https://s.weibo.com/weibo?q=%E6%98%9F%E5%85%89%E5%A4%A7%E8%B5%8F+%E9%98%B5%E5%AE%B9) — 37.8万 · 盛典
23. [云初令定档](https://s.weibo.com/weibo?q=%23%E4%BA%91%E5%88%9D%E4%BB%A4%E5%AE%9A%E6%A1%A3%23) — 36万 · 剧集
24. [suk道歉](https://s.weibo.com/weibo?q=%23suk%E9%81%93%E6%AD%89%23) — 35.3万
25. [车企11月销量数据](https://s.weibo.com/weibo?q=%23%E8%BD%A6%E4%BC%8111%E6%9C%88%E9%94%80%E9%87%8F%E6%95%B0%E6%8D%AE%23) — 35.3万 · 新
26. [男子赴泰被绑绑匪称埋地里了](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E8%B5%B4%E6%B3%B0%E8%A2%AB%E7%BB%91%E7%BB%91%E5%8C%AA%E7%A7%B0%E5%9F%8B%E5%9C%B0%E9%87%8C%E4%BA%86%23) — 35.3万 · 新
27. [曝王耀庆已离婚](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E7%8E%8B%E8%80%80%E5%BA%86%E5%B7%B2%E7%A6%BB%E5%A9%9A%23) — 35.3万 · 热
28. [孩子没生殖器涉事医院已成被执行人](https://s.weibo.com/weibo?q=%23%E5%AD%A9%E5%AD%90%E6%B2%A1%E7%94%9F%E6%AE%96%E5%99%A8%E6%B6%89%E4%BA%8B%E5%8C%BB%E9%99%A2%E5%B7%B2%E6%88%90%E8%A2%AB%E6%89%A7%E8%A1%8C%E4%BA%BA%23) — 35.3万 · 热
29. [许飞入伍正连退伍副团](https://s.weibo.com/weibo?q=%23%E8%AE%B8%E9%A3%9E%E5%85%A5%E4%BC%8D%E6%AD%A3%E8%BF%9E%E9%80%80%E4%BC%8D%E5%89%AF%E5%9B%A2%23) — 35.3万 · 新
30. [20岁中国在日男子月台推人致死被捕](https://s.weibo.com/weibo?q=%2320%E5%B2%81%E4%B8%AD%E5%9B%BD%E5%9C%A8%E6%97%A5%E7%94%B7%E5%AD%90%E6%9C%88%E5%8F%B0%E6%8E%A8%E4%BA%BA%E8%87%B4%E6%AD%BB%E8%A2%AB%E6%8D%95%23) — 35.3万 · 新
31. [王耀庆被曝离婚仅托人别追问](https://s.weibo.com/weibo?q=%E7%8E%8B%E8%80%80%E5%BA%86%E8%A2%AB%E6%9B%9D%E7%A6%BB%E5%A9%9A%E4%BB%85%E6%89%98%E4%BA%BA%E5%88%AB%E8%BF%BD%E9%97%AE) — 35.3万 · 新
32. [孩子出生没生殖器医院判赔11万](https://s.weibo.com/weibo?q=%23%E5%AD%A9%E5%AD%90%E5%87%BA%E7%94%9F%E6%B2%A1%E7%94%9F%E6%AE%96%E5%99%A8%E5%8C%BB%E9%99%A2%E5%88%A4%E8%B5%9411%E4%B8%87%23) — 35.3万 · 新
33. [泰国最大商业财团继承人意外身亡](https://s.weibo.com/weibo?q=%23%E6%B3%B0%E5%9B%BD%E6%9C%80%E5%A4%A7%E5%95%86%E4%B8%9A%E8%B4%A2%E5%9B%A2%E7%BB%A7%E6%89%BF%E4%BA%BA%E6%84%8F%E5%A4%96%E8%BA%AB%E4%BA%A1%23) — 35.3万 · 新
34. [唐飞虎入职Anthropic](https://s.weibo.com/weibo?q=%23%E5%94%90%E9%A3%9E%E8%99%8E%E5%85%A5%E8%81%8CAnthropic%23) — 35.3万 · 新
35. [刘耀文张真源严浩翔本名时代少年团](https://s.weibo.com/weibo?q=%23%E5%88%98%E8%80%80%E6%96%87%E5%BC%A0%E7%9C%9F%E6%BA%90%E4%B8%A5%E6%B5%A9%E7%BF%94%E6%9C%AC%E5%90%8D%E6%97%B6%E4%BB%A3%E5%B0%91%E5%B9%B4%E5%9B%A2%23) — 35.3万 · 新
36. [曝48岁杨谨华怀孕](https://s.weibo.com/weibo?q=%23%E6%9B%9D48%E5%B2%81%E6%9D%A8%E8%B0%A8%E5%8D%8E%E6%80%80%E5%AD%95%23) — 35.3万 · 新
37. [厉娜的聊天记录](https://s.weibo.com/weibo?q=%23%E5%8E%89%E5%A8%9C%E7%9A%84%E8%81%8A%E5%A4%A9%E8%AE%B0%E5%BD%95%23) — 35.3万
38. [iPhone18全球首发9G内存](https://s.weibo.com/weibo?q=iPhone18%E5%85%A8%E7%90%83%E9%A6%96%E5%8F%919G%E5%86%85%E5%AD%98) — 35.3万
39. [张予曦又美美地走花路了](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E4%BA%88%E6%9B%A6%E5%8F%88%E7%BE%8E%E7%BE%8E%E5%9C%B0%E8%B5%B0%E8%8A%B1%E8%B7%AF%E4%BA%86%23) — 35.3万 · 新
40. [郑渊洁再次力挺许飞](https://s.weibo.com/weibo?q=%23%E9%83%91%E6%B8%8A%E6%B4%81%E5%86%8D%E6%AC%A1%E5%8A%9B%E6%8C%BA%E8%AE%B8%E9%A3%9E%23) — 35.3万 · 新
41. [A股大妖股跌停](https://s.weibo.com/weibo?q=%23A%E8%82%A1%E5%A4%A7%E5%A6%96%E8%82%A1%E8%B7%8C%E5%81%9C%23) — 35.3万 · 新
42. [人类进化出大拇指不止为了划屏幕](https://s.weibo.com/weibo?q=%23%E4%BA%BA%E7%B1%BB%E8%BF%9B%E5%8C%96%E5%87%BA%E5%A4%A7%E6%8B%87%E6%8C%87%E4%B8%8D%E6%AD%A2%E4%B8%BA%E4%BA%86%E5%88%92%E5%B1%8F%E5%B9%95%23) — 35.2万 · 新
43. [有点理解演员为啥很容易因戏生情了](https://s.weibo.com/weibo?q=%23%E6%9C%89%E7%82%B9%E7%90%86%E8%A7%A3%E6%BC%94%E5%91%98%E4%B8%BA%E5%95%A5%E5%BE%88%E5%AE%B9%E6%98%93%E5%9B%A0%E6%88%8F%E7%94%9F%E6%83%85%E4%BA%86%23) — 35.2万
44. [官方通报12名师范生被口头解聘](https://s.weibo.com/weibo?q=%23%E5%AE%98%E6%96%B9%E9%80%9A%E6%8A%A512%E5%90%8D%E5%B8%88%E8%8C%83%E7%94%9F%E8%A2%AB%E5%8F%A3%E5%A4%B4%E8%A7%A3%E8%81%98%23) — 35.2万
45. [小马哥离世后账户仅剩2千多元](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E9%A9%AC%E5%93%A5%E7%A6%BB%E4%B8%96%E5%90%8E%E8%B4%A6%E6%88%B7%E4%BB%85%E5%89%A92%E5%8D%83%E5%A4%9A%E5%85%83%23) — 35.2万 · 新
46. [厉娜说别在群里说私下问她肯定说](https://s.weibo.com/weibo?q=%23%E5%8E%89%E5%A8%9C%E8%AF%B4%E5%88%AB%E5%9C%A8%E7%BE%A4%E9%87%8C%E8%AF%B4%E7%A7%81%E4%B8%8B%E9%97%AE%E5%A5%B9%E8%82%AF%E5%AE%9A%E8%AF%B4%23) — 35.2万 · 新
47. [曝BLG选择Diable原因](https://s.weibo.com/weibo?q=%23%E6%9B%9DBLG%E9%80%89%E6%8B%A9Diable%E5%8E%9F%E5%9B%A0%23) — 35.1万 · 新
48. [广西一男子带妻儿小区内射击流浪猫](https://s.weibo.com/weibo?q=%23%E5%B9%BF%E8%A5%BF%E4%B8%80%E7%94%B7%E5%AD%90%E5%B8%A6%E5%A6%BB%E5%84%BF%E5%B0%8F%E5%8C%BA%E5%86%85%E5%B0%84%E5%87%BB%E6%B5%81%E6%B5%AA%E7%8C%AB%23) — 35.1万 · 新
49. [张本智和致敬樊振东引国乒机制热议](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E6%9C%AC%E6%99%BA%E5%92%8C%E8%87%B4%E6%95%AC%E6%A8%8A%E6%8C%AF%E4%B8%9C%E5%BC%95%E5%9B%BD%E4%B9%92%E6%9C%BA%E5%88%B6%E7%83%AD%E8%AE%AE%23) — 35.1万
50. [杨利伟首飞26秒以为要牺牲](https://s.weibo.com/weibo?q=%E6%9D%A8%E5%88%A9%E4%BC%9F%E9%A6%96%E9%A3%9E26%E7%A7%92%E4%BB%A5%E4%B8%BA%E8%A6%81%E7%89%BA%E7%89%B2) — 35.1万 · 新

### 抖音

1. [火箭110:105战胜湖人](https://www.douyin.com/search/%E7%81%AB%E7%AE%AD110:105%E6%88%98%E8%83%9C%E6%B9%96%E4%BA%BA) — 1210.5万
2. [丁俊晖击败卡特进16强](https://www.douyin.com/search/%E4%B8%81%E4%BF%8A%E6%99%96%E5%87%BB%E8%B4%A5%E5%8D%A1%E7%89%B9%E8%BF%9B16%E5%BC%BA) — 1210.1万
3. [西班牙首相桑切斯承认败选](https://www.douyin.com/search/%E8%A5%BF%E7%8F%AD%E7%89%99%E9%A6%96%E7%9B%B8%E6%A1%91%E5%88%87%E6%96%AF%E6%89%BF%E8%AE%A4%E8%B4%A5%E9%80%89) — 1190.5万
4. [宪法点亮生活](https://www.douyin.com/search/%E5%AE%AA%E6%B3%95%E7%82%B9%E4%BA%AE%E7%94%9F%E6%B4%BB) — 1153.6万
5. [摄影师拍到神舟返回绝美画面](https://www.douyin.com/search/%E6%91%84%E5%BD%B1%E5%B8%88%E6%8B%8D%E5%88%B0%E7%A5%9E%E8%88%9F%E8%BF%94%E5%9B%9E%E7%BB%9D%E7%BE%8E%E7%94%BB%E9%9D%A2) — 1150.1万
6. [前10月我国交通出行573.7亿人次](https://www.douyin.com/search/%E5%89%8D10%E6%9C%88%E6%88%91%E5%9B%BD%E4%BA%A4%E9%80%9A%E5%87%BA%E8%A1%8C573.7%E4%BA%BF%E4%BA%BA%E6%AC%A1) — 1117.3万
7. [U17国足今晚迎战塞尔维亚](https://www.douyin.com/search/U17%E5%9B%BD%E8%B6%B3%E4%BB%8A%E6%99%9A%E8%BF%8E%E6%88%98%E5%A1%9E%E5%B0%94%E7%BB%B4%E4%BA%9A) — 1109.7万
8. [等一场十二月的奇迹](https://www.douyin.com/search/%E7%AD%89%E4%B8%80%E5%9C%BA%E5%8D%81%E4%BA%8C%E6%9C%88%E7%9A%84%E5%A5%87%E8%BF%B9) — 1079.6万
9. [航天员出舱为什么要抬着走](https://www.douyin.com/search/%E8%88%AA%E5%A4%A9%E5%91%98%E5%87%BA%E8%88%B1%E4%B8%BA%E4%BB%80%E4%B9%88%E8%A6%81%E6%8A%AC%E7%9D%80%E8%B5%B0) — 1075.1万
10. [2026年最后一个月来了](https://www.douyin.com/search/2026%E5%B9%B4%E6%9C%80%E5%90%8E%E4%B8%80%E4%B8%AA%E6%9C%88%E6%9D%A5%E4%BA%86) — 1041.3万
11. [王者荣耀S46赛季前瞻](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80S46%E8%B5%9B%E5%AD%A3%E5%89%8D%E7%9E%BB) — 959.4万
12. [神舟二十三号返回全记录](https://www.douyin.com/search/%E7%A5%9E%E8%88%9F%E4%BA%8C%E5%8D%81%E4%B8%89%E5%8F%B7%E8%BF%94%E5%9B%9E%E5%85%A8%E8%AE%B0%E5%BD%95) — 958.9万
13. [王楚钦3:0战胜关文皓](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A63:0%E6%88%98%E8%83%9C%E5%85%B3%E6%96%87%E7%9A%93) — 944.8万
14. [冬天属于短外套还是长外套](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E5%B1%9E%E4%BA%8E%E7%9F%AD%E5%A4%96%E5%A5%97%E8%BF%98%E6%98%AF%E9%95%BF%E5%A4%96%E5%A5%97) — 943.4万
15. [晒晒我的年度宝藏好物](https://www.douyin.com/search/%E6%99%92%E6%99%92%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%AE%9D%E8%97%8F%E5%A5%BD%E7%89%A9) — 926.2万
16. [沙棘给黄河泥沙按下减速键](https://www.douyin.com/search/%E6%B2%99%E6%A3%98%E7%BB%99%E9%BB%84%E6%B2%B3%E6%B3%A5%E6%B2%99%E6%8C%89%E4%B8%8B%E5%87%8F%E9%80%9F%E9%94%AE) — 919.3万
17. [两京十五日带火于谦祠祭拜潮](https://www.douyin.com/search/%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E5%B8%A6%E7%81%AB%E4%BA%8E%E8%B0%A6%E7%A5%A0%E7%A5%AD%E6%8B%9C%E6%BD%AE) — 917.9万
18. [非洲菊花环好出片](https://www.douyin.com/search/%E9%9D%9E%E6%B4%B2%E8%8F%8A%E8%8A%B1%E7%8E%AF%E5%A5%BD%E5%87%BA%E7%89%87) — 917.5万
19. [赵怀真玩法升级爆料](https://www.douyin.com/search/%E8%B5%B5%E6%80%80%E7%9C%9F%E7%8E%A9%E6%B3%95%E5%8D%87%E7%BA%A7%E7%88%86%E6%96%99) — 901.4万
20. [朝阳群众 朝真相出发](https://www.douyin.com/search/%E6%9C%9D%E9%98%B3%E7%BE%A4%E4%BC%97%20%E6%9C%9D%E7%9C%9F%E7%9B%B8%E5%87%BA%E5%8F%91) — 892.2万
21. [又是一年退伍季](https://www.douyin.com/search/%E5%8F%88%E6%98%AF%E4%B8%80%E5%B9%B4%E9%80%80%E4%BC%8D%E5%AD%A3) — 879.8万
22. [3名航天员平安抵达北京](https://www.douyin.com/search/3%E5%90%8D%E8%88%AA%E5%A4%A9%E5%91%98%E5%B9%B3%E5%AE%89%E6%8A%B5%E8%BE%BE%E5%8C%97%E4%BA%AC) — 878.5万
23. [孙志洋任武汉市委书记](https://www.douyin.com/search/%E5%AD%99%E5%BF%97%E6%B4%8B%E4%BB%BB%E6%AD%A6%E6%B1%89%E5%B8%82%E5%A7%94%E4%B9%A6%E8%AE%B0) — 873.8万
24. [即将迎来2026年盛大退场](https://www.douyin.com/search/%E5%8D%B3%E5%B0%86%E8%BF%8E%E6%9D%A52026%E5%B9%B4%E7%9B%9B%E5%A4%A7%E9%80%80%E5%9C%BA) — 867.9万
25. [大宋舞王丝滑摇](https://www.douyin.com/search/%E5%A4%A7%E5%AE%8B%E8%88%9E%E7%8E%8B%E4%B8%9D%E6%BB%91%E6%91%87) — 851.8万
26. [金正恩将访华](https://www.douyin.com/search/%E9%87%91%E6%AD%A3%E6%81%A9%E5%B0%86%E8%AE%BF%E5%8D%8E) — 849.6万
27. [把繁荣主义带进冬天](https://www.douyin.com/search/%E6%8A%8A%E7%B9%81%E8%8D%A3%E4%B8%BB%E4%B9%89%E5%B8%A6%E8%BF%9B%E5%86%AC%E5%A4%A9) — 844.9万
28. [金正恩访华](https://www.douyin.com/search/%E9%87%91%E6%AD%A3%E6%81%A9%E8%AE%BF%E5%8D%8E) — 840.6万
29. [你正缘名字里有什么字](https://www.douyin.com/search/%E4%BD%A0%E6%AD%A3%E7%BC%98%E5%90%8D%E5%AD%97%E9%87%8C%E6%9C%89%E4%BB%80%E4%B9%88%E5%AD%97) — 837.6万
30. [吴宜泽6:5击败霍尔特晋级16强](https://www.douyin.com/search/%E5%90%B4%E5%AE%9C%E6%B3%BD6:5%E5%87%BB%E8%B4%A5%E9%9C%8D%E5%B0%94%E7%89%B9%E6%99%8B%E7%BA%A716%E5%BC%BA) — 831.2万
31. [你这辈子最不后悔和谁做朋友](https://www.douyin.com/search/%E4%BD%A0%E8%BF%99%E8%BE%88%E5%AD%90%E6%9C%80%E4%B8%8D%E5%90%8E%E6%82%94%E5%92%8C%E8%B0%81%E5%81%9A%E6%9C%8B%E5%8F%8B) — 809.8万
32. [冬日户外穿搭日记](https://www.douyin.com/search/%E5%86%AC%E6%97%A5%E6%88%B7%E5%A4%96%E7%A9%BF%E6%90%AD%E6%97%A5%E8%AE%B0) — 802.3万
33. [云初令定档](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E5%AE%9A%E6%A1%A3) — 782.6万
34. [我要上抖音非遗博物馆](https://www.douyin.com/search/%E6%88%91%E8%A6%81%E4%B8%8A%E6%8A%96%E9%9F%B3%E9%9D%9E%E9%81%97%E5%8D%9A%E7%89%A9%E9%A6%86) — 782.4万
35. [王者伽罗新增法阵位移机制](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E4%BC%BD%E7%BD%97%E6%96%B0%E5%A2%9E%E6%B3%95%E9%98%B5%E4%BD%8D%E7%A7%BB%E6%9C%BA%E5%88%B6) — 780.9万
36. [成毅破万福利手势舞上新了](https://www.douyin.com/search/%E6%88%90%E6%AF%85%E7%A0%B4%E4%B8%87%E7%A6%8F%E5%88%A9%E6%89%8B%E5%8A%BF%E8%88%9E%E4%B8%8A%E6%96%B0%E4%BA%86) — 778.9万
37. [白小纯的嘉年华变成了公益基金](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%9A%84%E5%98%89%E5%B9%B4%E5%8D%8E%E5%8F%98%E6%88%90%E4%BA%86%E5%85%AC%E7%9B%8A%E5%9F%BA%E9%87%91) — 778.6万
38. [烟火美食夯吃挑战巅峰赛](https://www.douyin.com/search/%E7%83%9F%E7%81%AB%E7%BE%8E%E9%A3%9F%E5%A4%AF%E5%90%83%E6%8C%91%E6%88%98%E5%B7%85%E5%B3%B0%E8%B5%9B) — 776.5万
39. [豹隐南山官宣杀青](https://www.douyin.com/search/%E8%B1%B9%E9%9A%90%E5%8D%97%E5%B1%B1%E5%AE%98%E5%AE%A3%E6%9D%80%E9%9D%92) — 775.7万
40. [第五人格春节前瞻定档](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E6%98%A5%E8%8A%82%E5%89%8D%E7%9E%BB%E5%AE%9A%E6%A1%A3) — 775.5万
41. [张馨予的覆面系还是太权威了](https://www.douyin.com/search/%E5%BC%A0%E9%A6%A8%E4%BA%88%E7%9A%84%E8%A6%86%E9%9D%A2%E7%B3%BB%E8%BF%98%E6%98%AF%E5%A4%AA%E6%9D%83%E5%A8%81%E4%BA%86) — 775.5万
42. [正式确诊为马天宇](https://www.douyin.com/search/%E6%AD%A3%E5%BC%8F%E7%A1%AE%E8%AF%8A%E4%B8%BA%E9%A9%AC%E5%A4%A9%E5%AE%87) — 774.8万
43. [嵊州小笼包没有不香的义务](https://www.douyin.com/search/%E5%B5%8A%E5%B7%9E%E5%B0%8F%E7%AC%BC%E5%8C%85%E6%B2%A1%E6%9C%89%E4%B8%8D%E9%A6%99%E7%9A%84%E4%B9%89%E5%8A%A1) — 774.5万
44. [等待紫金3.0的我belike](https://www.douyin.com/search/%E7%AD%89%E5%BE%85%E7%B4%AB%E9%87%913.0%E7%9A%84%E6%88%91belike) — 774.4万
45. [第一桶金盲拼的才是真手气](https://www.douyin.com/search/%E7%AC%AC%E4%B8%80%E6%A1%B6%E9%87%91%E7%9B%B2%E6%8B%BC%E7%9A%84%E6%89%8D%E6%98%AF%E7%9C%9F%E6%89%8B%E6%B0%94) — 774.3万
46. [王者新战士英雄伏鹤技能爆料](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E6%88%98%E5%A3%AB%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E6%8A%80%E8%83%BD%E7%88%86%E6%96%99) — 774.2万
47. [小u郁达成首个女瓦千分亚服第一](https://www.douyin.com/search/%E5%B0%8Fu%E9%83%81%E8%BE%BE%E6%88%90%E9%A6%96%E4%B8%AA%E5%A5%B3%E7%93%A6%E5%8D%83%E5%88%86%E4%BA%9A%E6%9C%8D%E7%AC%AC%E4%B8%80) — 773.8万
48. [看法令纹女王re后会友期笑到崩溃](https://www.douyin.com/search/%E7%9C%8B%E6%B3%95%E4%BB%A4%E7%BA%B9%E5%A5%B3%E7%8E%8Bre%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E7%AC%91%E5%88%B0%E5%B4%A9%E6%BA%83) — 773.4万
49. [给闺蜜定制的男友快来认领了](https://www.douyin.com/search/%E7%BB%99%E9%97%BA%E8%9C%9C%E5%AE%9A%E5%88%B6%E7%9A%84%E7%94%B7%E5%8F%8B%E5%BF%AB%E6%9D%A5%E8%AE%A4%E9%A2%86%E4%BA%86) — 772.2万
50. [全网爆火AI短剧工作流全公开](https://www.douyin.com/search/%E5%85%A8%E7%BD%91%E7%88%86%E7%81%ABAI%E7%9F%AD%E5%89%A7%E5%B7%A5%E4%BD%9C%E6%B5%81%E5%85%A8%E5%85%AC%E5%BC%80) — 772.1万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-01.md)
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
