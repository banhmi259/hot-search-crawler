# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-08 13:27**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [在美华人与黑人矛盾激化](https://s.weibo.com/weibo?q=%23%E5%9C%A8%E7%BE%8E%E5%8D%8E%E4%BA%BA%E4%B8%8E%E9%BB%91%E4%BA%BA%E7%9F%9B%E7%9B%BE%E6%BF%80%E5%8C%96%23) — 185.3万 · 新
2. [哥哥聊天只打字妹妹报警确认其遇害](https://s.weibo.com/weibo?q=%23%E5%93%A5%E5%93%A5%E8%81%8A%E5%A4%A9%E5%8F%AA%E6%89%93%E5%AD%97%E5%A6%B9%E5%A6%B9%E6%8A%A5%E8%AD%A6%E7%A1%AE%E8%AE%A4%E5%85%B6%E9%81%87%E5%AE%B3%23) — 157.8万 · 新
3. [特朗普说我不在乎他12岁还是100岁](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E8%AF%B4%E6%88%91%E4%B8%8D%E5%9C%A8%E4%B9%8E%E4%BB%9612%E5%B2%81%E8%BF%98%E6%98%AF100%E5%B2%81%23) — 119万 · 新
4. [珠海抬头就是航展名场面](https://s.weibo.com/weibo?q=%23%E7%8F%A0%E6%B5%B7%E6%8A%AC%E5%A4%B4%E5%B0%B1%E6%98%AF%E8%88%AA%E5%B1%95%E5%90%8D%E5%9C%BA%E9%9D%A2%23) — 118.2万 · 新
5. [没有成本全是利润](https://s.weibo.com/weibo?q=%23%E6%B2%A1%E6%9C%89%E6%88%90%E6%9C%AC%E5%85%A8%E6%98%AF%E5%88%A9%E6%B6%A6%23) — 104.7万 · 热
6. [纽约地铁又一名亚裔遇袭](https://s.weibo.com/weibo?q=%E7%BA%BD%E7%BA%A6%E5%9C%B0%E9%93%81%E5%8F%88%E4%B8%80%E5%90%8D%E4%BA%9A%E8%A3%94%E9%81%87%E8%A2%AD) — 94.3万
7. [178厘米儿子不满14岁还得挂儿科](https://s.weibo.com/weibo?q=%23178%E5%8E%98%E7%B1%B3%E5%84%BF%E5%AD%90%E4%B8%8D%E6%BB%A114%E5%B2%81%E8%BF%98%E5%BE%97%E6%8C%82%E5%84%BF%E7%A7%91%23) — 92.6万 · 热
8. [现在吊水扎针都发展到这个程度了](https://s.weibo.com/weibo?q=%23%E7%8E%B0%E5%9C%A8%E5%90%8A%E6%B0%B4%E6%89%8E%E9%92%88%E9%83%BD%E5%8F%91%E5%B1%95%E5%88%B0%E8%BF%99%E4%B8%AA%E7%A8%8B%E5%BA%A6%E4%BA%86%23) — 92.1万 · 新
9. [新跑男和五哈的出场费](https://s.weibo.com/weibo?q=%23%E6%96%B0%E8%B7%91%E7%94%B7%E5%92%8C%E4%BA%94%E5%93%88%E7%9A%84%E5%87%BA%E5%9C%BA%E8%B4%B9%23) — 77.7万 · 新
10. [两名试飞员牺牲前说再做一遍一二三](https://s.weibo.com/weibo?q=%E4%B8%A4%E5%90%8D%E8%AF%95%E9%A3%9E%E5%91%98%E7%89%BA%E7%89%B2%E5%89%8D%E8%AF%B4%E5%86%8D%E5%81%9A%E4%B8%80%E9%81%8D%E4%B8%80%E4%BA%8C%E4%B8%89) — 66万
11. [影视寒冬已经寒到电视剧里了](https://s.weibo.com/weibo?q=%E5%BD%B1%E8%A7%86%E5%AF%92%E5%86%AC%E5%B7%B2%E7%BB%8F%E5%AF%92%E5%88%B0%E7%94%B5%E8%A7%86%E5%89%A7%E9%87%8C%E4%BA%86) — 59万 · 新
12. [桂D7B755隧道教科书式救援](https://s.weibo.com/weibo?q=%23%E6%A1%82D7B755%E9%9A%A7%E9%81%93%E6%95%99%E7%A7%91%E4%B9%A6%E5%BC%8F%E6%95%91%E6%8F%B4%23) — 56.4万
13. [谷爱凌ins转发了自己的时尚帖](https://s.weibo.com/weibo?q=%E8%B0%B7%E7%88%B1%E5%87%8Cins%E8%BD%AC%E5%8F%91%E4%BA%86%E8%87%AA%E5%B7%B1%E7%9A%84%E6%97%B6%E5%B0%9A%E5%B8%96) — 52.5万 · 新
14. [文化中国行大雪节气](https://s.weibo.com/weibo?q=%23%E6%96%87%E5%8C%96%E4%B8%AD%E5%9B%BD%E8%A1%8C%E5%A4%A7%E9%9B%AA%E8%8A%82%E6%B0%94%23) — 52.5万
15. [网传秦岚辛芷蕾胡先煦赵昭仪新综艺](https://s.weibo.com/weibo?q=%23%E7%BD%91%E4%BC%A0%E7%A7%A6%E5%B2%9A%E8%BE%9B%E8%8A%B7%E8%95%BE%E8%83%A1%E5%85%88%E7%85%A6%E8%B5%B5%E6%98%AD%E4%BB%AA%E6%96%B0%E7%BB%BC%E8%89%BA%23) — 52.3万 · 综艺
16. [社保基金股票投资上限40%](https://s.weibo.com/weibo?q=%E7%A4%BE%E4%BF%9D%E5%9F%BA%E9%87%91%E8%82%A1%E7%A5%A8%E6%8A%95%E8%B5%84%E4%B8%8A%E9%99%9040%25) — 51.9万
17. [纽约地铁又发生一起命案](https://s.weibo.com/weibo?q=%23%E7%BA%BD%E7%BA%A6%E5%9C%B0%E9%93%81%E5%8F%88%E5%8F%91%E7%94%9F%E4%B8%80%E8%B5%B7%E5%91%BD%E6%A1%88%23) — 51.5万
18. [现发4第九期封神](https://s.weibo.com/weibo?q=%23%E7%8E%B0%E5%8F%914%E7%AC%AC%E4%B9%9D%E6%9C%9F%E5%B0%81%E7%A5%9E%23) — 50.9万 · 综艺
19. [李昀锐李雪领衔主演](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E6%98%80%E9%94%90%E6%9D%8E%E9%9B%AA%E9%A2%86%E8%A1%94%E4%B8%BB%E6%BC%94%23) — 50.8万 · 新
20. [印度网红拍干净列车被垃圾抢镜](https://s.weibo.com/weibo?q=%E5%8D%B0%E5%BA%A6%E7%BD%91%E7%BA%A2%E6%8B%8D%E5%B9%B2%E5%87%80%E5%88%97%E8%BD%A6%E8%A2%AB%E5%9E%83%E5%9C%BE%E6%8A%A2%E9%95%9C) — 50.6万
21. [刘涛飞奔迎接王子文](https://s.weibo.com/weibo?q=%23%E5%88%98%E6%B6%9B%E9%A3%9E%E5%A5%94%E8%BF%8E%E6%8E%A5%E7%8E%8B%E5%AD%90%E6%96%87%23) — 49.9万 · 综艺
22. [梁杰财家属称不想要仇恨或报复](https://s.weibo.com/weibo?q=%23%E6%A2%81%E6%9D%B0%E8%B4%A2%E5%AE%B6%E5%B1%9E%E7%A7%B0%E4%B8%8D%E6%83%B3%E8%A6%81%E4%BB%87%E6%81%A8%E6%88%96%E6%8A%A5%E5%A4%8D%23) — 49.6万
23. [女童抑郁住院期间遭患者家属猥亵](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E7%AB%A5%E6%8A%91%E9%83%81%E4%BD%8F%E9%99%A2%E6%9C%9F%E9%97%B4%E9%81%AD%E6%82%A3%E8%80%85%E5%AE%B6%E5%B1%9E%E7%8C%A5%E4%BA%B5%23) — 49.4万 · 热
24. [纽约市长说梁杰财遇袭案卑劣至极](https://s.weibo.com/weibo?q=%23%E7%BA%BD%E7%BA%A6%E5%B8%82%E9%95%BF%E8%AF%B4%E6%A2%81%E6%9D%B0%E8%B4%A2%E9%81%87%E8%A2%AD%E6%A1%88%E5%8D%91%E5%8A%A3%E8%87%B3%E6%9E%81%23) — 47.8万
25. [新聊斋预告尺度](https://s.weibo.com/weibo?q=%23%E6%96%B0%E8%81%8A%E6%96%8B%E9%A2%84%E5%91%8A%E5%B0%BA%E5%BA%A6%23) — 47.7万
26. [suk被制裁](https://s.weibo.com/weibo?q=%23suk%E8%A2%AB%E5%88%B6%E8%A3%81%23) — 47.3万 · 新
27. [网友称suk直播吓人](https://s.weibo.com/weibo?q=%E7%BD%91%E5%8F%8B%E7%A7%B0suk%E7%9B%B4%E6%92%AD%E5%90%93%E4%BA%BA) — 45.3万
28. [多家车企智驾要收费了](https://s.weibo.com/weibo?q=%23%E5%A4%9A%E5%AE%B6%E8%BD%A6%E4%BC%81%E6%99%BA%E9%A9%BE%E8%A6%81%E6%94%B6%E8%B4%B9%E4%BA%86%23) — 44.9万
29. [库里复出命中不看筐三分](https://s.weibo.com/weibo?q=%E5%BA%93%E9%87%8C%E5%A4%8D%E5%87%BA%E5%91%BD%E4%B8%AD%E4%B8%8D%E7%9C%8B%E7%AD%90%E4%B8%89%E5%88%86) — 37.5万 · 新
30. [人民日报谈赵丽颖等人担任体制内职务](https://s.weibo.com/weibo?q=%23%E4%BA%BA%E6%B0%91%E6%97%A5%E6%8A%A5%E8%B0%88%E8%B5%B5%E4%B8%BD%E9%A2%96%E7%AD%89%E4%BA%BA%E6%8B%85%E4%BB%BB%E4%BD%93%E5%88%B6%E5%86%85%E8%81%8C%E5%8A%A1%23) — 37.5万 · 热
31. [家长呼吁取消家委会和护校岗](https://s.weibo.com/weibo?q=%E5%AE%B6%E9%95%BF%E5%91%BC%E5%90%81%E5%8F%96%E6%B6%88%E5%AE%B6%E5%A7%94%E4%BC%9A%E5%92%8C%E6%8A%A4%E6%A0%A1%E5%B2%97) — 37.5万 · 新
32. [青稚被多方要说法](https://s.weibo.com/weibo?q=%E9%9D%92%E7%A8%9A%E8%A2%AB%E5%A4%9A%E6%96%B9%E8%A6%81%E8%AF%B4%E6%B3%95) — 37.5万
33. [特朗普发文纪念珍珠港事件85周年](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%9C%97%E6%99%AE%E5%8F%91%E6%96%87%E7%BA%AA%E5%BF%B5%E7%8F%8D%E7%8F%A0%E6%B8%AF%E4%BA%8B%E4%BB%B685%E5%91%A8%E5%B9%B4%23) — 37.5万 · 新
34. [吴彦祖 低头忍让已经行不通](https://s.weibo.com/weibo?q=%E5%90%B4%E5%BD%A6%E7%A5%96+%E4%BD%8E%E5%A4%B4%E5%BF%8D%E8%AE%A9%E5%B7%B2%E7%BB%8F%E8%A1%8C%E4%B8%8D%E9%80%9A) — 37.3万 · 新
35. [乐华艺人经纪业务收入近4亿](https://s.weibo.com/weibo?q=%E4%B9%90%E5%8D%8E%E8%89%BA%E4%BA%BA%E7%BB%8F%E7%BA%AA%E4%B8%9A%E5%8A%A1%E6%94%B6%E5%85%A5%E8%BF%914%E4%BA%BF) — 37.3万
36. [张佳宁产后首条动态](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E4%BD%B3%E5%AE%81%E4%BA%A7%E5%90%8E%E9%A6%96%E6%9D%A1%E5%8A%A8%E6%80%81%23) — 37万 · 新
37. [刘念被公司告了](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%BF%B5%E8%A2%AB%E5%85%AC%E5%8F%B8%E5%91%8A%E4%BA%86%23) — 35.6万
38. [陈赫展示自己在上海的豪宅](https://s.weibo.com/weibo?q=%23%E9%99%88%E8%B5%AB%E5%B1%95%E7%A4%BA%E8%87%AA%E5%B7%B1%E5%9C%A8%E4%B8%8A%E6%B5%B7%E7%9A%84%E8%B1%AA%E5%AE%85%23) — 35.5万 · 热
39. [PEL素质课](https://s.weibo.com/weibo?q=%23PEL%E7%B4%A0%E8%B4%A8%E8%AF%BE%23) — 32.5万 · 新
40. [田嘉瑞陈妍希领衔主演百妖谱](https://s.weibo.com/weibo?q=%23%E7%94%B0%E5%98%89%E7%91%9E%E9%99%88%E5%A6%8D%E5%B8%8C%E9%A2%86%E8%A1%94%E4%B8%BB%E6%BC%94%E7%99%BE%E5%A6%96%E8%B0%B1%23) — 30.1万 · 新
41. [女童住院遭猥亵母亲将追究医院责任](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E7%AB%A5%E4%BD%8F%E9%99%A2%E9%81%AD%E7%8C%A5%E4%BA%B5%E6%AF%8D%E4%BA%B2%E5%B0%86%E8%BF%BD%E7%A9%B6%E5%8C%BB%E9%99%A2%E8%B4%A3%E4%BB%BB%23) — 30万 · 新
42. [短剧顶流刘念事件](https://s.weibo.com/weibo?q=%23%E7%9F%AD%E5%89%A7%E9%A1%B6%E6%B5%81%E5%88%98%E5%BF%B5%E4%BA%8B%E4%BB%B6%23) — 29.9万
43. [U17世界杯四强欧洲球队占3席](https://s.weibo.com/weibo?q=%23U17%E4%B8%96%E7%95%8C%E6%9D%AF%E5%9B%9B%E5%BC%BA%E6%AC%A7%E6%B4%B2%E7%90%83%E9%98%9F%E5%8D%A03%E5%B8%AD%23) — 29.8万 · 新
44. [已婚女子趁男友午睡将其杀害](https://s.weibo.com/weibo?q=%23%E5%B7%B2%E5%A9%9A%E5%A5%B3%E5%AD%90%E8%B6%81%E7%94%B7%E5%8F%8B%E5%8D%88%E7%9D%A1%E5%B0%86%E5%85%B6%E6%9D%80%E5%AE%B3%23) — 29.6万 · 新
45. [见春天](https://s.weibo.com/weibo?q=%E8%A7%81%E6%98%A5%E5%A4%A9) — 29.5万 · 新
46. [张震岳方回应低俗言论](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E9%9C%87%E5%B2%B3%E6%96%B9%E5%9B%9E%E5%BA%94%E4%BD%8E%E4%BF%97%E8%A8%80%E8%AE%BA%23) — 29.4万
47. [青稚 益禾堂](https://s.weibo.com/weibo?q=%E9%9D%92%E7%A8%9A+%E7%9B%8A%E7%A6%BE%E5%A0%82) — 29.3万 · 新
48. [陈赫 贤合庄](https://s.weibo.com/weibo?q=%E9%99%88%E8%B5%AB+%E8%B4%A4%E5%90%88%E5%BA%84) — 29.2万 · 新
49. [曝黄旭熙要结婚](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E9%BB%84%E6%97%AD%E7%86%99%E8%A6%81%E7%BB%93%E5%A9%9A%23) — 29.1万
50. [白小纯8个密友 青稚](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF8%E4%B8%AA%E5%AF%86%E5%8F%8B+%E9%9D%92%E7%A8%9A) — 27.9万 · 新

### 抖音

1. [外交部强烈谴责巴基斯坦恐袭事件](https://www.douyin.com/search/%E5%A4%96%E4%BA%A4%E9%83%A8%E5%BC%BA%E7%83%88%E8%B0%B4%E8%B4%A3%E5%B7%B4%E5%9F%BA%E6%96%AF%E5%9D%A6%E6%81%90%E8%A2%AD%E4%BA%8B%E4%BB%B6) — 1215.8万
2. [勇士120:119险胜鹈鹕](https://www.douyin.com/search/%E5%8B%87%E5%A3%AB120:119%E9%99%A9%E8%83%9C%E9%B9%88%E9%B9%95) — 1185.2万
3. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 1175万
4. [中国航展30年有何变化](https://www.douyin.com/search/%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%9530%E5%B9%B4%E6%9C%89%E4%BD%95%E5%8F%98%E5%8C%96) — 1138.5万
5. [这堂青春课跨越百年而来](https://www.douyin.com/search/%E8%BF%99%E5%A0%82%E9%9D%92%E6%98%A5%E8%AF%BE%E8%B7%A8%E8%B6%8A%E7%99%BE%E5%B9%B4%E8%80%8C%E6%9D%A5) — 1138.4万
6. [歼35A飞行表演尾焰喷出马赫环](https://www.douyin.com/search/%E6%AD%BC35A%E9%A3%9E%E8%A1%8C%E8%A1%A8%E6%BC%94%E5%B0%BE%E7%84%B0%E5%96%B7%E5%87%BA%E9%A9%AC%E8%B5%AB%E7%8E%AF) — 1138万
7. [2026我的旅途之最](https://www.douyin.com/search/2026%E6%88%91%E7%9A%84%E6%97%85%E9%80%94%E4%B9%8B%E6%9C%80) — 1070.5万
8. [程鑫凯100:58战胜尼克杨](https://www.douyin.com/search/%E7%A8%8B%E9%91%AB%E5%87%AF100:58%E6%88%98%E8%83%9C%E5%B0%BC%E5%85%8B%E6%9D%A8) — 1068.4万
9. [勇士对阵鹈鹕](https://www.douyin.com/search/%E5%8B%87%E5%A3%AB%E5%AF%B9%E9%98%B5%E9%B9%88%E9%B9%95) — 1055.4万
10. [英媒称曼城将被扣207分](https://www.douyin.com/search/%E8%8B%B1%E5%AA%92%E7%A7%B0%E6%9B%BC%E5%9F%8E%E5%B0%86%E8%A2%AB%E6%89%A3207%E5%88%86) — 1054.1万
11. [请选择你的冬日本命旅行](https://www.douyin.com/search/%E8%AF%B7%E9%80%89%E6%8B%A9%E4%BD%A0%E7%9A%84%E5%86%AC%E6%97%A5%E6%9C%AC%E5%91%BD%E6%97%85%E8%A1%8C) — 1039.7万
12. [南北方就这样在两个季节](https://www.douyin.com/search/%E5%8D%97%E5%8C%97%E6%96%B9%E5%B0%B1%E8%BF%99%E6%A0%B7%E5%9C%A8%E4%B8%A4%E4%B8%AA%E5%AD%A3%E8%8A%82) — 943.6万
13. [许昕现身甲亢哥直播间互动](https://www.douyin.com/search/%E8%AE%B8%E6%98%95%E7%8E%B0%E8%BA%AB%E7%94%B2%E4%BA%A2%E5%93%A5%E7%9B%B4%E6%92%AD%E9%97%B4%E4%BA%92%E5%8A%A8) — 935.4万
14. [爸妈勇闯后浪秘密基地](https://www.douyin.com/search/%E7%88%B8%E5%A6%88%E5%8B%87%E9%97%AF%E5%90%8E%E6%B5%AA%E7%A7%98%E5%AF%86%E5%9F%BA%E5%9C%B0) — 929万
15. [木子和溜溜回归了](https://www.douyin.com/search/%E6%9C%A8%E5%AD%90%E5%92%8C%E6%BA%9C%E6%BA%9C%E5%9B%9E%E5%BD%92%E4%BA%86) — 928.8万
16. [用破古西坡哟打开冬日穿搭](https://www.douyin.com/search/%E7%94%A8%E7%A0%B4%E5%8F%A4%E8%A5%BF%E5%9D%A1%E5%93%9F%E6%89%93%E5%BC%80%E5%86%AC%E6%97%A5%E7%A9%BF%E6%90%AD) — 925.9万
17. [热爱生活的人永远闪闪发光](https://www.douyin.com/search/%E7%83%AD%E7%88%B1%E7%94%9F%E6%B4%BB%E7%9A%84%E4%BA%BA%E6%B0%B8%E8%BF%9C%E9%97%AA%E9%97%AA%E5%8F%91%E5%85%89) — 923.7万
18. [美股三大股指收盘集体下跌](https://www.douyin.com/search/%E7%BE%8E%E8%82%A1%E4%B8%89%E5%A4%A7%E8%82%A1%E6%8C%87%E6%94%B6%E7%9B%98%E9%9B%86%E4%BD%93%E4%B8%8B%E8%B7%8C) — 917.1万
19. [雪天路滑来学企鹅步](https://www.douyin.com/search/%E9%9B%AA%E5%A4%A9%E8%B7%AF%E6%BB%91%E6%9D%A5%E5%AD%A6%E4%BC%81%E9%B9%85%E6%AD%A5) — 915.4万
20. [抖音落日合唱派对宁波场官宣](https://www.douyin.com/search/%E6%8A%96%E9%9F%B3%E8%90%BD%E6%97%A5%E5%90%88%E5%94%B1%E6%B4%BE%E5%AF%B9%E5%AE%81%E6%B3%A2%E5%9C%BA%E5%AE%98%E5%AE%A3) — 914.4万
21. [雪中悍刀行动画定档](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E5%AE%9A%E6%A1%A3) — 913.7万
22. [国家数据集团发布严正声明](https://www.douyin.com/search/%E5%9B%BD%E5%AE%B6%E6%95%B0%E6%8D%AE%E9%9B%86%E5%9B%A2%E5%8F%91%E5%B8%83%E4%B8%A5%E6%AD%A3%E5%A3%B0%E6%98%8E) — 913.3万
23. [终于等到李荣浩版我不难过](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E7%AD%89%E5%88%B0%E6%9D%8E%E8%8D%A3%E6%B5%A9%E7%89%88%E6%88%91%E4%B8%8D%E9%9A%BE%E8%BF%87) — 913.1万
24. [我曾想一路的往上高飞](https://www.douyin.com/search/%E6%88%91%E6%9B%BE%E6%83%B3%E4%B8%80%E8%B7%AF%E7%9A%84%E5%BE%80%E4%B8%8A%E9%AB%98%E9%A3%9E) — 909.2万
25. [圣诞出片穿搭来了](https://www.douyin.com/search/%E5%9C%A3%E8%AF%9E%E5%87%BA%E7%89%87%E7%A9%BF%E6%90%AD%E6%9D%A5%E4%BA%86) — 903.5万
26. [堆雪人大赛开始了](https://www.douyin.com/search/%E5%A0%86%E9%9B%AA%E4%BA%BA%E5%A4%A7%E8%B5%9B%E5%BC%80%E5%A7%8B%E4%BA%86) — 899万
27. [国乒夺冠后集体打包熊猫玩偶](https://www.douyin.com/search/%E5%9B%BD%E4%B9%92%E5%A4%BA%E5%86%A0%E5%90%8E%E9%9B%86%E4%BD%93%E6%89%93%E5%8C%85%E7%86%8A%E7%8C%AB%E7%8E%A9%E5%81%B6) — 898.4万
28. [巴恩斯54分追平猛龙队史纪录](https://www.douyin.com/search/%E5%B7%B4%E6%81%A9%E6%96%AF54%E5%88%86%E8%BF%BD%E5%B9%B3%E7%8C%9B%E9%BE%99%E9%98%9F%E5%8F%B2%E7%BA%AA%E5%BD%95) — 894.1万
29. [送你一朵雪玫瑰](https://www.douyin.com/search/%E9%80%81%E4%BD%A0%E4%B8%80%E6%9C%B5%E9%9B%AA%E7%8E%AB%E7%91%B0) — 892万
30. [特朗普回应中国厨师被殴身亡](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E5%9B%9E%E5%BA%94%E4%B8%AD%E5%9B%BD%E5%8E%A8%E5%B8%88%E8%A2%AB%E6%AE%B4%E8%BA%AB%E4%BA%A1) — 888.6万
31. [陈赫回应在五哈里被拆家](https://www.douyin.com/search/%E9%99%88%E8%B5%AB%E5%9B%9E%E5%BA%94%E5%9C%A8%E4%BA%94%E5%93%88%E9%87%8C%E8%A2%AB%E6%8B%86%E5%AE%B6) — 887.9万
32. [上海男篮裁掉拉塞尔](https://www.douyin.com/search/%E4%B8%8A%E6%B5%B7%E7%94%B7%E7%AF%AE%E8%A3%81%E6%8E%89%E6%8B%89%E5%A1%9E%E5%B0%94) — 886.2万
33. [古早滤镜氛围感的神](https://www.douyin.com/search/%E5%8F%A4%E6%97%A9%E6%BB%A4%E9%95%9C%E6%B0%9B%E5%9B%B4%E6%84%9F%E7%9A%84%E7%A5%9E) — 884.1万
34. [牙克石糖葫芦树开启宠客模式](https://www.douyin.com/search/%E7%89%99%E5%85%8B%E7%9F%B3%E7%B3%96%E8%91%AB%E8%8A%A6%E6%A0%91%E5%BC%80%E5%90%AF%E5%AE%A0%E5%AE%A2%E6%A8%A1%E5%BC%8F) — 880.9万
35. [最近掉发好严重](https://www.douyin.com/search/%E6%9C%80%E8%BF%91%E6%8E%89%E5%8F%91%E5%A5%BD%E4%B8%A5%E9%87%8D) — 874.5万
36. [那威遗体告别仪式在京举行](https://www.douyin.com/search/%E9%82%A3%E5%A8%81%E9%81%97%E4%BD%93%E5%91%8A%E5%88%AB%E4%BB%AA%E5%BC%8F%E5%9C%A8%E4%BA%AC%E4%B8%BE%E8%A1%8C) — 867.4万
37. [冬天的第一个超大大大草莓桶](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E7%9A%84%E7%AC%AC%E4%B8%80%E4%B8%AA%E8%B6%85%E5%A4%A7%E5%A4%A7%E5%A4%A7%E8%8D%89%E8%8E%93%E6%A1%B6) — 857.3万
38. [有一种美叫故宫雪](https://www.douyin.com/search/%E6%9C%89%E4%B8%80%E7%A7%8D%E7%BE%8E%E5%8F%AB%E6%95%85%E5%AE%AB%E9%9B%AA) — 831.9万
39. [热乎乎的美味在民间](https://www.douyin.com/search/%E7%83%AD%E4%B9%8E%E4%B9%8E%E7%9A%84%E7%BE%8E%E5%91%B3%E5%9C%A8%E6%B0%91%E9%97%B4) — 828.6万
40. [雪花多舍不得冬天](https://www.douyin.com/search/%E9%9B%AA%E8%8A%B1%E5%A4%9A%E8%88%8D%E4%B8%8D%E5%BE%97%E5%86%AC%E5%A4%A9) — 821.1万
41. [你的世界不缺我吗 好可惜](https://www.douyin.com/search/%E4%BD%A0%E7%9A%84%E4%B8%96%E7%95%8C%E4%B8%8D%E7%BC%BA%E6%88%91%E5%90%97%20%E5%A5%BD%E5%8F%AF%E6%83%9C) — 819.9万
42. [初雪当然要记录啊](https://www.douyin.com/search/%E5%88%9D%E9%9B%AA%E5%BD%93%E7%84%B6%E8%A6%81%E8%AE%B0%E5%BD%95%E5%95%8A) — 806.8万
43. [这个男明星神图单发系列夯爆了](https://www.douyin.com/search/%E8%BF%99%E4%B8%AA%E7%94%B7%E6%98%8E%E6%98%9F%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91%E7%B3%BB%E5%88%97%E5%A4%AF%E7%88%86%E4%BA%86) — 802.4万
44. [甲亢哥与田一名合唱](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E4%B8%8E%E7%94%B0%E4%B8%80%E5%90%8D%E5%90%88%E5%94%B1) — 800.4万
45. [马拉松选手向志愿者喷吐口水被罚](https://www.douyin.com/search/%E9%A9%AC%E6%8B%89%E6%9D%BE%E9%80%89%E6%89%8B%E5%90%91%E5%BF%97%E6%84%BF%E8%80%85%E5%96%B7%E5%90%90%E5%8F%A3%E6%B0%B4%E8%A2%AB%E7%BD%9A) — 799.6万
46. [宝石老舅把尖叫之夜变成点兵现场](https://www.douyin.com/search/%E5%AE%9D%E7%9F%B3%E8%80%81%E8%88%85%E6%8A%8A%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%8F%98%E6%88%90%E7%82%B9%E5%85%B5%E7%8E%B0%E5%9C%BA) — 789.2万
47. [甲亢哥的三折叠从海里回来了](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E7%9A%84%E4%B8%89%E6%8A%98%E5%8F%A0%E4%BB%8E%E6%B5%B7%E9%87%8C%E5%9B%9E%E6%9D%A5%E4%BA%86) — 782.6万
48. [家乡这口非遗把我香迷糊了](https://www.douyin.com/search/%E5%AE%B6%E4%B9%A1%E8%BF%99%E5%8F%A3%E9%9D%9E%E9%81%97%E6%8A%8A%E6%88%91%E9%A6%99%E8%BF%B7%E7%B3%8A%E4%BA%86) — 781.2万
49. [峨眉山女弟子版学功夫练武术](https://www.douyin.com/search/%E5%B3%A8%E7%9C%89%E5%B1%B1%E5%A5%B3%E5%BC%9F%E5%AD%90%E7%89%88%E5%AD%A6%E5%8A%9F%E5%A4%AB%E7%BB%83%E6%AD%A6%E6%9C%AF) — 781.2万
50. [甲亢哥卤鹅哥上海重逢](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%8D%A4%E9%B9%85%E5%93%A5%E4%B8%8A%E6%B5%B7%E9%87%8D%E9%80%A2) — 780.6万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-08.md)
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
