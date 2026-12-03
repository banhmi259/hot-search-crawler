# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-03 14:47**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [父亲贷款凑15万彩礼儿子订婚14天分手](https://s.weibo.com/weibo?q=%23%E7%88%B6%E4%BA%B2%E8%B4%B7%E6%AC%BE%E5%87%9115%E4%B8%87%E5%BD%A9%E7%A4%BC%E5%84%BF%E5%AD%90%E8%AE%A2%E5%A9%9A14%E5%A4%A9%E5%88%86%E6%89%8B%23) — 141.7万 · 新
2. [中千万大奖瞒妻子12年男子称消耗完了](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%8D%83%E4%B8%87%E5%A4%A7%E5%A5%96%E7%9E%92%E5%A6%BB%E5%AD%9012%E5%B9%B4%E7%94%B7%E5%AD%90%E7%A7%B0%E6%B6%88%E8%80%97%E5%AE%8C%E4%BA%86%23) — 95.3万
3. [读懂中国必须读懂中国式现代化](https://s.weibo.com/weibo?q=%23%E8%AF%BB%E6%87%82%E4%B8%AD%E5%9B%BD%E5%BF%85%E9%A1%BB%E8%AF%BB%E6%87%82%E4%B8%AD%E5%9B%BD%E5%BC%8F%E7%8E%B0%E4%BB%A3%E5%8C%96%23) — 85万
4. [白小纯 为啥要和好](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF+%E4%B8%BA%E5%95%A5%E8%A6%81%E5%92%8C%E5%A5%BD) — 83.8万 · 热
5. [多发一个月工资不敢贪](https://s.weibo.com/weibo?q=%E5%A4%9A%E5%8F%91%E4%B8%80%E4%B8%AA%E6%9C%88%E5%B7%A5%E8%B5%84%E4%B8%8D%E6%95%A2%E8%B4%AA) — 80.4万 · 新
6. [再也不相信芒果剪辑了](https://s.weibo.com/weibo?q=%23%E5%86%8D%E4%B9%9F%E4%B8%8D%E7%9B%B8%E4%BF%A1%E8%8A%92%E6%9E%9C%E5%89%AA%E8%BE%91%E4%BA%86%23) — 75.5万 · 新
7. [全面推行中小学教师交流轮岗](https://s.weibo.com/weibo?q=%E5%85%A8%E9%9D%A2%E6%8E%A8%E8%A1%8C%E4%B8%AD%E5%B0%8F%E5%AD%A6%E6%95%99%E5%B8%88%E4%BA%A4%E6%B5%81%E8%BD%AE%E5%B2%97) — 57.2万
8. [曝王子璇写序和三万块隔了一年](https://s.weibo.com/weibo?q=%E6%9B%9D%E7%8E%8B%E5%AD%90%E7%92%87%E5%86%99%E5%BA%8F%E5%92%8C%E4%B8%89%E4%B8%87%E5%9D%97%E9%9A%94%E4%BA%86%E4%B8%80%E5%B9%B4) — 56万 · 热
9. [KSG声明](https://s.weibo.com/weibo?q=KSG%E5%A3%B0%E6%98%8E) — 49.5万 · 新
10. [丈夫瞒妻12年千万彩票奖被判分500万](https://s.weibo.com/weibo?q=%23%E4%B8%88%E5%A4%AB%E7%9E%92%E5%A6%BB12%E5%B9%B4%E5%8D%83%E4%B8%87%E5%BD%A9%E7%A5%A8%E5%A5%96%E8%A2%AB%E5%88%A4%E5%88%86500%E4%B8%87%23) — 48.9万
11. [红果](https://s.weibo.com/weibo?q=%E7%BA%A2%E6%9E%9C) — 48.2万 · 热
12. [一句前夫哥玩笑被罚500](https://s.weibo.com/weibo?q=%E4%B8%80%E5%8F%A5%E5%89%8D%E5%A4%AB%E5%93%A5%E7%8E%A9%E7%AC%91%E8%A2%AB%E7%BD%9A500) — 47.1万
13. [小红书公关负责人被指恐吓嘉宾](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E7%BA%A2%E4%B9%A6%E5%85%AC%E5%85%B3%E8%B4%9F%E8%B4%A3%E4%BA%BA%E8%A2%AB%E6%8C%87%E6%81%90%E5%90%93%E5%98%89%E5%AE%BE%23) — 46.8万 · 新
14. [白小纯首个淘汰](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E9%A6%96%E4%B8%AA%E6%B7%98%E6%B1%B0%23) — 45.8万 · 热
15. [厉娜开始心疼许飞](https://s.weibo.com/weibo?q=%23%E5%8E%89%E5%A8%9C%E5%BC%80%E5%A7%8B%E5%BF%83%E7%96%BC%E8%AE%B8%E9%A3%9E%23) — 45.3万 · 新
16. [尖叫之夜阵容](https://s.weibo.com/weibo?q=%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E9%98%B5%E5%AE%B9) — 40.7万 · 新
17. [李敏镐回春](https://s.weibo.com/weibo?q=%E6%9D%8E%E6%95%8F%E9%95%90%E5%9B%9E%E6%98%A5) — 39.3万 · 新
18. [与于东来酒吧热舞女子已抵达许昌](https://s.weibo.com/weibo?q=%23%E4%B8%8E%E4%BA%8E%E4%B8%9C%E6%9D%A5%E9%85%92%E5%90%A7%E7%83%AD%E8%88%9E%E5%A5%B3%E5%AD%90%E5%B7%B2%E6%8A%B5%E8%BE%BE%E8%AE%B8%E6%98%8C%23) — 35.7万 · 新
19. [谢娜AI图当事博主回应](https://s.weibo.com/weibo?q=%E8%B0%A2%E5%A8%9CAI%E5%9B%BE%E5%BD%93%E4%BA%8B%E5%8D%9A%E4%B8%BB%E5%9B%9E%E5%BA%94) — 35.7万
20. [金正恩参观天津市规划展览馆](https://s.weibo.com/weibo?q=%23%E9%87%91%E6%AD%A3%E6%81%A9%E5%8F%82%E8%A7%82%E5%A4%A9%E6%B4%A5%E5%B8%82%E8%A7%84%E5%88%92%E5%B1%95%E8%A7%88%E9%A6%86%23) — 35.7万 · 新
21. [许飞爆哭是因为心疼厉娜](https://s.weibo.com/weibo?q=%23%E8%AE%B8%E9%A3%9E%E7%88%86%E5%93%AD%E6%98%AF%E5%9B%A0%E4%B8%BA%E5%BF%83%E7%96%BC%E5%8E%89%E5%A8%9C%23) — 35.7万 · 新
22. [iOS输入法 文字恐怖谷](https://s.weibo.com/weibo?q=iOS%E8%BE%93%E5%85%A5%E6%B3%95+%E6%96%87%E5%AD%97%E6%81%90%E6%80%96%E8%B0%B7) — 35.7万
23. [文王](https://s.weibo.com/weibo?q=%E6%96%87%E7%8E%8B) — 35.7万 · 新
24. [谢娜全平台删除争议AI图](https://s.weibo.com/weibo?q=%23%E8%B0%A2%E5%A8%9C%E5%85%A8%E5%B9%B3%E5%8F%B0%E5%88%A0%E9%99%A4%E4%BA%89%E8%AE%AEAI%E5%9B%BE%23) — 35.7万 · 热
25. [曝iPhone20Pro告别直屏](https://s.weibo.com/weibo?q=%E6%9B%9DiPhone20Pro%E5%91%8A%E5%88%AB%E7%9B%B4%E5%B1%8F) — 35.7万
26. [太阳鹈鹕交易](https://s.weibo.com/weibo?q=%23%E5%A4%AA%E9%98%B3%E9%B9%88%E9%B9%95%E4%BA%A4%E6%98%93%23) — 35.7万 · 新
27. [订婚14天分手女方称已怀孕](https://s.weibo.com/weibo?q=%23%E8%AE%A2%E5%A9%9A14%E5%A4%A9%E5%88%86%E6%89%8B%E5%A5%B3%E6%96%B9%E7%A7%B0%E5%B7%B2%E6%80%80%E5%AD%95%23) — 35.7万 · 新
28. [厄尔尼诺 冬天开花](https://s.weibo.com/weibo?q=%23%E5%8E%84%E5%B0%94%E5%B0%BC%E8%AF%BA+%E5%86%AC%E5%A4%A9%E5%BC%80%E8%8A%B1%23) — 35.7万
29. [小伙给女友送排骨花6万配送费](https://s.weibo.com/weibo?q=%23%E5%B0%8F%E4%BC%99%E7%BB%99%E5%A5%B3%E5%8F%8B%E9%80%81%E6%8E%92%E9%AA%A8%E8%8A%B16%E4%B8%87%E9%85%8D%E9%80%81%E8%B4%B9%23) — 35.7万
30. [巴菲特](https://s.weibo.com/weibo?q=%E5%B7%B4%E8%8F%B2%E7%89%B9) — 35.7万
31. [王安宇杀回现偶了](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AE%89%E5%AE%87%E6%9D%80%E5%9B%9E%E7%8E%B0%E5%81%B6%E4%BA%86%23) — 35.7万 · 剧集
32. [白鹿又给内娱一些审美积累](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E5%8F%88%E7%BB%99%E5%86%85%E5%A8%B1%E4%B8%80%E4%BA%9B%E5%AE%A1%E7%BE%8E%E7%A7%AF%E7%B4%AF%23) — 35.6万
33. [王力宏李靓蕾五年生了三个孩子](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%8A%9B%E5%AE%8F%E6%9D%8E%E9%9D%93%E8%95%BE%E4%BA%94%E5%B9%B4%E7%94%9F%E4%BA%86%E4%B8%89%E4%B8%AA%E5%AD%A9%E5%AD%90%23) — 35.6万
34. [尼泊尔泥石流3915人遇难](https://s.weibo.com/weibo?q=%23%E5%B0%BC%E6%B3%8A%E5%B0%94%E6%B3%A5%E7%9F%B3%E6%B5%813915%E4%BA%BA%E9%81%87%E9%9A%BE%23) — 35.6万
35. [赵丽颖环球人物增刊](https://s.weibo.com/weibo?q=%E8%B5%B5%E4%B8%BD%E9%A2%96%E7%8E%AF%E7%90%83%E4%BA%BA%E7%89%A9%E5%A2%9E%E5%88%8A) — 35.6万
36. [胡先煦王安宇身高差](https://s.weibo.com/weibo?q=%23%E8%83%A1%E5%85%88%E7%85%A6%E7%8E%8B%E5%AE%89%E5%AE%87%E8%BA%AB%E9%AB%98%E5%B7%AE%23) — 35.6万 · 综艺
37. [万项妈妈发文](https://s.weibo.com/weibo?q=%E4%B8%87%E9%A1%B9%E5%A6%88%E5%A6%88%E5%8F%91%E6%96%87) — 35.6万 · 新
38. [青稚夏决出场动作](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E5%A4%8F%E5%86%B3%E5%87%BA%E5%9C%BA%E5%8A%A8%E4%BD%9C%23) — 35.6万 · 新
39. [高钾吸管](https://s.weibo.com/weibo?q=%E9%AB%98%E9%92%BE%E5%90%B8%E7%AE%A1) — 35.6万 · 新
40. [刘亦菲还在用后置自拍](https://s.weibo.com/weibo?q=%23%E5%88%98%E4%BA%A6%E8%8F%B2%E8%BF%98%E5%9C%A8%E7%94%A8%E5%90%8E%E7%BD%AE%E8%87%AA%E6%8B%8D%23) — 35.6万 · 新
41. [男子买彩票中千万大奖瞒妻子12年](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E4%B9%B0%E5%BD%A9%E7%A5%A8%E4%B8%AD%E5%8D%83%E4%B8%87%E5%A4%A7%E5%A5%96%E7%9E%92%E5%A6%BB%E5%AD%9012%E5%B9%B4%23) — 35.6万
42. [好心收留无家可归女子反被顺走三千](https://s.weibo.com/weibo?q=%E5%A5%BD%E5%BF%83%E6%94%B6%E7%95%99%E6%97%A0%E5%AE%B6%E5%8F%AF%E5%BD%92%E5%A5%B3%E5%AD%90%E5%8F%8D%E8%A2%AB%E9%A1%BA%E8%B5%B0%E4%B8%89%E5%8D%83) — 35.6万 · 新
43. [曝iPhone20Pro钛金属中框](https://s.weibo.com/weibo?q=%E6%9B%9DiPhone20Pro%E9%92%9B%E9%87%91%E5%B1%9E%E4%B8%AD%E6%A1%86) — 35.6万 · 新
44. [曝湖南卫视跨年cp唱歌](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%B9%96%E5%8D%97%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4cp%E5%94%B1%E6%AD%8C%23) — 35.5万 · 新
45. [盛艾敬腹肌](https://s.weibo.com/weibo?q=%E7%9B%9B%E8%89%BE%E6%95%AC%E8%85%B9%E8%82%8C) — 35.5万
46. [央视披露中国人形机器兵](https://s.weibo.com/weibo?q=%23%E5%A4%AE%E8%A7%86%E6%8A%AB%E9%9C%B2%E4%B8%AD%E5%9B%BD%E4%BA%BA%E5%BD%A2%E6%9C%BA%E5%99%A8%E5%85%B5%23) — 35.5万 · 新
47. [情侣跪地抢救的老人离世其家属发声](https://s.weibo.com/weibo?q=%23%E6%83%85%E4%BE%A3%E8%B7%AA%E5%9C%B0%E6%8A%A2%E6%95%91%E7%9A%84%E8%80%81%E4%BA%BA%E7%A6%BB%E4%B8%96%E5%85%B6%E5%AE%B6%E5%B1%9E%E5%8F%91%E5%A3%B0%23) — 35.5万 · 新
48. [山西管牛奶叫法把东北人整不会了](https://s.weibo.com/weibo?q=%E5%B1%B1%E8%A5%BF%E7%AE%A1%E7%89%9B%E5%A5%B6%E5%8F%AB%E6%B3%95%E6%8A%8A%E4%B8%9C%E5%8C%97%E4%BA%BA%E6%95%B4%E4%B8%8D%E4%BC%9A%E4%BA%86) — 35.5万
49. [老外吃回锅肉后人生都不一样了](https://s.weibo.com/weibo?q=%E8%80%81%E5%A4%96%E5%90%83%E5%9B%9E%E9%94%85%E8%82%89%E5%90%8E%E4%BA%BA%E7%94%9F%E9%83%BD%E4%B8%8D%E4%B8%80%E6%A0%B7%E4%BA%86) — 35.5万
50. [阿富汗100万女性失去救命服务](https://s.weibo.com/weibo?q=%E9%98%BF%E5%AF%8C%E6%B1%97100%E4%B8%87%E5%A5%B3%E6%80%A7%E5%A4%B1%E5%8E%BB%E6%95%91%E5%91%BD%E6%9C%8D%E5%8A%A1) — 35.5万

### 抖音

1. [金正恩参访天津后启程回国](https://www.douyin.com/search/%E9%87%91%E6%AD%A3%E6%81%A9%E5%8F%82%E8%AE%BF%E5%A4%A9%E6%B4%A5%E5%90%8E%E5%90%AF%E7%A8%8B%E5%9B%9E%E5%9B%BD) — 1203.6万
2. [76人119:103战胜掘金](https://www.douyin.com/search/76%E4%BA%BA119:103%E6%88%98%E8%83%9C%E6%8E%98%E9%87%91) — 1149.8万
3. [我国成功发射空间试验器组合体](https://www.douyin.com/search/%E6%88%91%E5%9B%BD%E6%88%90%E5%8A%9F%E5%8F%91%E5%B0%84%E7%A9%BA%E9%97%B4%E8%AF%95%E9%AA%8C%E5%99%A8%E7%BB%84%E5%90%88%E4%BD%93) — 1111.3万
4. [4名中国人涉贩卖人口在菲被捕](https://www.douyin.com/search/4%E5%90%8D%E4%B8%AD%E5%9B%BD%E4%BA%BA%E6%B6%89%E8%B4%A9%E5%8D%96%E4%BA%BA%E5%8F%A3%E5%9C%A8%E8%8F%B2%E8%A2%AB%E6%8D%95) — 1103.2万
5. [第三届吉林冰雪宣推活动](https://www.douyin.com/search/%E7%AC%AC%E4%B8%89%E5%B1%8A%E5%90%89%E6%9E%97%E5%86%B0%E9%9B%AA%E5%AE%A3%E6%8E%A8%E6%B4%BB%E5%8A%A8) — 1047.9万
6. [巴萨2:1马竞](https://www.douyin.com/search/%E5%B7%B4%E8%90%A82:1%E9%A9%AC%E7%AB%9E) — 1043.8万
7. [东部战区就东海战备巡航发声](https://www.douyin.com/search/%E4%B8%9C%E9%83%A8%E6%88%98%E5%8C%BA%E5%B0%B1%E4%B8%9C%E6%B5%B7%E6%88%98%E5%A4%87%E5%B7%A1%E8%88%AA%E5%8F%91%E5%A3%B0) — 932.2万
8. [神厨小福贵庆祝中餐申遗成功](https://www.douyin.com/search/%E7%A5%9E%E5%8E%A8%E5%B0%8F%E7%A6%8F%E8%B4%B5%E5%BA%86%E7%A5%9D%E4%B8%AD%E9%A4%90%E7%94%B3%E9%81%97%E6%88%90%E5%8A%9F) — 924.2万
9. [湖南省委原书记沈晓明被查](https://www.douyin.com/search/%E6%B9%96%E5%8D%97%E7%9C%81%E5%A7%94%E5%8E%9F%E4%B9%A6%E8%AE%B0%E6%B2%88%E6%99%93%E6%98%8E%E8%A2%AB%E6%9F%A5) — 918.7万
10. [英超切尔西2:1胜水晶宫](https://www.douyin.com/search/%E8%8B%B1%E8%B6%85%E5%88%87%E5%B0%94%E8%A5%BF2:1%E8%83%9C%E6%B0%B4%E6%99%B6%E5%AE%AB) — 915.3万
11. [杰伦格林德章泰穆雷互换](https://www.douyin.com/search/%E6%9D%B0%E4%BC%A6%E6%A0%BC%E6%9E%97%E5%BE%B7%E7%AB%A0%E6%B3%B0%E7%A9%86%E9%9B%B7%E4%BA%92%E6%8D%A2) — 913.7万
12. [纽卡斯尔联2:1击败曼联](https://www.douyin.com/search/%E7%BA%BD%E5%8D%A1%E6%96%AF%E5%B0%94%E8%81%942:1%E5%87%BB%E8%B4%A5%E6%9B%BC%E8%81%94) — 913.2万
13. [火旺一口气官宣16首歌](https://www.douyin.com/search/%E7%81%AB%E6%97%BA%E4%B8%80%E5%8F%A3%E6%B0%94%E5%AE%98%E5%AE%A316%E9%A6%96%E6%AD%8C) — 910.9万
14. [最好吃的抖音非遗嘉年华来了](https://www.douyin.com/search/%E6%9C%80%E5%A5%BD%E5%90%83%E7%9A%84%E6%8A%96%E9%9F%B3%E9%9D%9E%E9%81%97%E5%98%89%E5%B9%B4%E5%8D%8E%E6%9D%A5%E4%BA%86) — 907.7万
15. [Steam冬促前史低盘点](https://www.douyin.com/search/Steam%E5%86%AC%E4%BF%83%E5%89%8D%E5%8F%B2%E4%BD%8E%E7%9B%98%E7%82%B9) — 902.8万
16. [暖暖入驻抖音](https://www.douyin.com/search/%E6%9A%96%E6%9A%96%E5%85%A5%E9%A9%BB%E6%8A%96%E9%9F%B3) — 900.4万
17. [王莉霞一审被判无期](https://www.douyin.com/search/%E7%8E%8B%E8%8E%89%E9%9C%9E%E4%B8%80%E5%AE%A1%E8%A2%AB%E5%88%A4%E6%97%A0%E6%9C%9F) — 895.8万
18. [蓝战非的韩国旅行实话局](https://www.douyin.com/search/%E8%93%9D%E6%88%98%E9%9D%9E%E7%9A%84%E9%9F%A9%E5%9B%BD%E6%97%85%E8%A1%8C%E5%AE%9E%E8%AF%9D%E5%B1%80) — 883.8万
19. [当你是最终反派但你状况百出](https://www.douyin.com/search/%E5%BD%93%E4%BD%A0%E6%98%AF%E6%9C%80%E7%BB%88%E5%8F%8D%E6%B4%BE%E4%BD%86%E4%BD%A0%E7%8A%B6%E5%86%B5%E7%99%BE%E5%87%BA) — 826.7万
20. [鹅毛大雪在阿勒泰具象化了](https://www.douyin.com/search/%E9%B9%85%E6%AF%9B%E5%A4%A7%E9%9B%AA%E5%9C%A8%E9%98%BF%E5%8B%92%E6%B3%B0%E5%85%B7%E8%B1%A1%E5%8C%96%E4%BA%86) — 811.8万
21. [盲选心动女嘉宾先声明不许反悔](https://www.douyin.com/search/%E7%9B%B2%E9%80%89%E5%BF%83%E5%8A%A8%E5%A5%B3%E5%98%89%E5%AE%BE%E5%85%88%E5%A3%B0%E6%98%8E%E4%B8%8D%E8%AE%B8%E5%8F%8D%E6%82%94) — 789.5万
22. [此刻的生活今晚开播](https://www.douyin.com/search/%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E4%BB%8A%E6%99%9A%E5%BC%80%E6%92%AD) — 777.9万
23. [库洛新游不完全燃烧首曝](https://www.douyin.com/search/%E5%BA%93%E6%B4%9B%E6%96%B0%E6%B8%B8%E4%B8%8D%E5%AE%8C%E5%85%A8%E7%87%83%E7%83%A7%E9%A6%96%E6%9B%9D) — 777.3万
24. [蔡徐坤演唱会厚嗓含金量](https://www.douyin.com/search/%E8%94%A1%E5%BE%90%E5%9D%A4%E6%BC%94%E5%94%B1%E4%BC%9A%E5%8E%9A%E5%97%93%E5%90%AB%E9%87%91%E9%87%8F) — 775.5万
25. [王者荣耀王维新皮肤翠染春山](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E8%8D%A3%E8%80%80%E7%8E%8B%E7%BB%B4%E6%96%B0%E7%9A%AE%E8%82%A4%E7%BF%A0%E6%9F%93%E6%98%A5%E5%B1%B1) — 774.9万
26. [我又懵懵懂懂过了一年](https://www.douyin.com/search/%E6%88%91%E5%8F%88%E6%87%B5%E6%87%B5%E6%87%82%E6%87%82%E8%BF%87%E4%BA%86%E4%B8%80%E5%B9%B4) — 774.8万
27. [喜人奇妙夜3阵容官宣](https://www.douyin.com/search/%E5%96%9C%E4%BA%BA%E5%A5%87%E5%A6%99%E5%A4%9C3%E9%98%B5%E5%AE%B9%E5%AE%98%E5%AE%A3) — 774.4万
28. [我跳舞给你看好吗](https://www.douyin.com/search/%E6%88%91%E8%B7%B3%E8%88%9E%E7%BB%99%E4%BD%A0%E7%9C%8B%E5%A5%BD%E5%90%97) — 773.8万
29. [五月天大电影官宣定档跨年](https://www.douyin.com/search/%E4%BA%94%E6%9C%88%E5%A4%A9%E5%A4%A7%E7%94%B5%E5%BD%B1%E5%AE%98%E5%AE%A3%E5%AE%9A%E6%A1%A3%E8%B7%A8%E5%B9%B4) — 773.3万
30. [长春动植物园来了位戏腔高手](https://www.douyin.com/search/%E9%95%BF%E6%98%A5%E5%8A%A8%E6%A4%8D%E7%89%A9%E5%9B%AD%E6%9D%A5%E4%BA%86%E4%BD%8D%E6%88%8F%E8%85%94%E9%AB%98%E6%89%8B) — 772.2万
31. [玩这项目像钻进滚筒洗衣机](https://www.douyin.com/search/%E7%8E%A9%E8%BF%99%E9%A1%B9%E7%9B%AE%E5%83%8F%E9%92%BB%E8%BF%9B%E6%BB%9A%E7%AD%92%E6%B4%97%E8%A1%A3%E6%9C%BA) — 771.4万
32. [2026尖叫之夜全阵容名单](https://www.douyin.com/search/2026%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%85%A8%E9%98%B5%E5%AE%B9%E5%90%8D%E5%8D%95) — 771.2万
33. [卢伟冰回应网友催更小米18](https://www.douyin.com/search/%E5%8D%A2%E4%BC%9F%E5%86%B0%E5%9B%9E%E5%BA%94%E7%BD%91%E5%8F%8B%E5%82%AC%E6%9B%B4%E5%B0%8F%E7%B1%B318) — 770万
34. [峨眉山女弟子拿下峨眉刺大结果](https://www.douyin.com/search/%E5%B3%A8%E7%9C%89%E5%B1%B1%E5%A5%B3%E5%BC%9F%E5%AD%90%E6%8B%BF%E4%B8%8B%E5%B3%A8%E7%9C%89%E5%88%BA%E5%A4%A7%E7%BB%93%E6%9E%9C) — 769.9万
35. [挑战叠加磁悬浮妆特效](https://www.douyin.com/search/%E6%8C%91%E6%88%98%E5%8F%A0%E5%8A%A0%E7%A3%81%E6%82%AC%E6%B5%AE%E5%A6%86%E7%89%B9%E6%95%88) — 769.8万
36. [哈尔滨真面包树让麻雀吃上自助](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E7%9C%9F%E9%9D%A2%E5%8C%85%E6%A0%91%E8%AE%A9%E9%BA%BB%E9%9B%80%E5%90%83%E4%B8%8A%E8%87%AA%E5%8A%A9) — 769.4万
37. [秋冬暖男简约穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E6%9A%96%E7%94%B7%E7%AE%80%E7%BA%A6%E7%A9%BF%E6%90%AD) — 768.8万
38. [白小纯雪地大片太权威了](https://www.douyin.com/search/%E7%99%BD%E5%B0%8F%E7%BA%AF%E9%9B%AA%E5%9C%B0%E5%A4%A7%E7%89%87%E5%A4%AA%E6%9D%83%E5%A8%81%E4%BA%86) — 768.8万
39. [父子手搓机甲机器人太酷了](https://www.douyin.com/search/%E7%88%B6%E5%AD%90%E6%89%8B%E6%90%93%E6%9C%BA%E7%94%B2%E6%9C%BA%E5%99%A8%E4%BA%BA%E5%A4%AA%E9%85%B7%E4%BA%86) — 768.5万
40. [王婆说媒现场太热闹了](https://www.douyin.com/search/%E7%8E%8B%E5%A9%86%E8%AF%B4%E5%AA%92%E7%8E%B0%E5%9C%BA%E5%A4%AA%E7%83%AD%E9%97%B9%E4%BA%86) — 768.4万
41. [秋冬高级感出片穿搭](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E9%AB%98%E7%BA%A7%E6%84%9F%E5%87%BA%E7%89%87%E7%A9%BF%E6%90%AD) — 767.7万
42. [韩系穿搭把黑色穿活了](https://www.douyin.com/search/%E9%9F%A9%E7%B3%BB%E7%A9%BF%E6%90%AD%E6%8A%8A%E9%BB%91%E8%89%B2%E7%A9%BF%E6%B4%BB%E4%BA%86) — 767.1万
43. [新声代合唱我乘着风飞过来](https://www.douyin.com/search/%E6%96%B0%E5%A3%B0%E4%BB%A3%E5%90%88%E5%94%B1%E6%88%91%E4%B9%98%E7%9D%80%E9%A3%8E%E9%A3%9E%E8%BF%87%E6%9D%A5) — 766.5万
44. [云南车牌山歌越听越上头](https://www.douyin.com/search/%E4%BA%91%E5%8D%97%E8%BD%A6%E7%89%8C%E5%B1%B1%E6%AD%8C%E8%B6%8A%E5%90%AC%E8%B6%8A%E4%B8%8A%E5%A4%B4) — 766.1万
45. [耐穿耐看的冬日穿搭](https://www.douyin.com/search/%E8%80%90%E7%A9%BF%E8%80%90%E7%9C%8B%E7%9A%84%E5%86%AC%E6%97%A5%E7%A9%BF%E6%90%AD) — 765.5万
46. [请选择你的入冬穿搭](https://www.douyin.com/search/%E8%AF%B7%E9%80%89%E6%8B%A9%E4%BD%A0%E7%9A%84%E5%85%A5%E5%86%AC%E7%A9%BF%E6%90%AD) — 765.4万
47. [为这口中国味道打call](https://www.douyin.com/search/%E4%B8%BA%E8%BF%99%E5%8F%A3%E4%B8%AD%E5%9B%BD%E5%91%B3%E9%81%93%E6%89%93call) — 764.9万
48. [女儿国游客个个都是身怀绝技](https://www.douyin.com/search/%E5%A5%B3%E5%84%BF%E5%9B%BD%E6%B8%B8%E5%AE%A2%E4%B8%AA%E4%B8%AA%E9%83%BD%E6%98%AF%E8%BA%AB%E6%80%80%E7%BB%9D%E6%8A%80) — 764.4万
49. [在新疆的每分每秒都超幸福](https://www.douyin.com/search/%E5%9C%A8%E6%96%B0%E7%96%86%E7%9A%84%E6%AF%8F%E5%88%86%E6%AF%8F%E7%A7%92%E9%83%BD%E8%B6%85%E5%B9%B8%E7%A6%8F) — 764.2万

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-03.md)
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
