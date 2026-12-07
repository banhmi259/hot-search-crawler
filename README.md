# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-08 00:21**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [178厘米儿子不满14岁还得挂儿科](https://s.weibo.com/weibo?q=%23178%E5%8E%98%E7%B1%B3%E5%84%BF%E5%AD%90%E4%B8%8D%E6%BB%A114%E5%B2%81%E8%BF%98%E5%BE%97%E6%8C%82%E5%84%BF%E7%A7%91%23) — 92.6万 · 热
2. [两名试飞员牺牲前说再做一遍一二三](https://s.weibo.com/weibo?q=%E4%B8%A4%E5%90%8D%E8%AF%95%E9%A3%9E%E5%91%98%E7%89%BA%E7%89%B2%E5%89%8D%E8%AF%B4%E5%86%8D%E5%81%9A%E4%B8%80%E9%81%8D%E4%B8%80%E4%BA%8C%E4%B8%89) — 66万
3. [文化中国行大雪节气](https://s.weibo.com/weibo?q=%23%E6%96%87%E5%8C%96%E4%B8%AD%E5%9B%BD%E8%A1%8C%E5%A4%A7%E9%9B%AA%E8%8A%82%E6%B0%94%23) — 52.5万
4. [网传秦岚辛芷蕾胡先煦赵昭仪新综艺](https://s.weibo.com/weibo?q=%23%E7%BD%91%E4%BC%A0%E7%A7%A6%E5%B2%9A%E8%BE%9B%E8%8A%B7%E8%95%BE%E8%83%A1%E5%85%88%E7%85%A6%E8%B5%B5%E6%98%AD%E4%BB%AA%E6%96%B0%E7%BB%BC%E8%89%BA%23) — 52.3万 · 综艺
5. [社保基金股票投资上限40%](https://s.weibo.com/weibo?q=%E7%A4%BE%E4%BF%9D%E5%9F%BA%E9%87%91%E8%82%A1%E7%A5%A8%E6%8A%95%E8%B5%84%E4%B8%8A%E9%99%9040%25) — 51.9万
6. [纽约地铁又发生一起命案](https://s.weibo.com/weibo?q=%23%E7%BA%BD%E7%BA%A6%E5%9C%B0%E9%93%81%E5%8F%88%E5%8F%91%E7%94%9F%E4%B8%80%E8%B5%B7%E5%91%BD%E6%A1%88%23) — 51.5万
7. [现发4第九期封神](https://s.weibo.com/weibo?q=%23%E7%8E%B0%E5%8F%914%E7%AC%AC%E4%B9%9D%E6%9C%9F%E5%B0%81%E7%A5%9E%23) — 50.9万 · 综艺
8. [印度网红拍干净列车被垃圾抢镜](https://s.weibo.com/weibo?q=%E5%8D%B0%E5%BA%A6%E7%BD%91%E7%BA%A2%E6%8B%8D%E5%B9%B2%E5%87%80%E5%88%97%E8%BD%A6%E8%A2%AB%E5%9E%83%E5%9C%BE%E6%8A%A2%E9%95%9C) — 50.6万
9. [刘涛飞奔迎接王子文](https://s.weibo.com/weibo?q=%23%E5%88%98%E6%B6%9B%E9%A3%9E%E5%A5%94%E8%BF%8E%E6%8E%A5%E7%8E%8B%E5%AD%90%E6%96%87%23) — 49.9万 · 综艺
10. [梁杰财家属称不想要仇恨或报复](https://s.weibo.com/weibo?q=%23%E6%A2%81%E6%9D%B0%E8%B4%A2%E5%AE%B6%E5%B1%9E%E7%A7%B0%E4%B8%8D%E6%83%B3%E8%A6%81%E4%BB%87%E6%81%A8%E6%88%96%E6%8A%A5%E5%A4%8D%23) — 49.6万
11. [女童抑郁住院期间遭患者家属猥亵](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E7%AB%A5%E6%8A%91%E9%83%81%E4%BD%8F%E9%99%A2%E6%9C%9F%E9%97%B4%E9%81%AD%E6%82%A3%E8%80%85%E5%AE%B6%E5%B1%9E%E7%8C%A5%E4%BA%B5%23) — 49.4万 · 热
12. [suk被制裁](https://s.weibo.com/weibo?q=%23suk%E8%A2%AB%E5%88%B6%E8%A3%81%23) — 47.3万 · 新
13. [网友称suk直播吓人](https://s.weibo.com/weibo?q=%E7%BD%91%E5%8F%8B%E7%A7%B0suk%E7%9B%B4%E6%92%AD%E5%90%93%E4%BA%BA) — 45.3万
14. [刘念被公司告了](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%BF%B5%E8%A2%AB%E5%85%AC%E5%8F%B8%E5%91%8A%E4%BA%86%23) — 35.6万
15. [陈赫展示自己在上海的豪宅](https://s.weibo.com/weibo?q=%23%E9%99%88%E8%B5%AB%E5%B1%95%E7%A4%BA%E8%87%AA%E5%B7%B1%E5%9C%A8%E4%B8%8A%E6%B5%B7%E7%9A%84%E8%B1%AA%E5%AE%85%23) — 35.5万 · 热
16. [PEL素质课](https://s.weibo.com/weibo?q=%23PEL%E7%B4%A0%E8%B4%A8%E8%AF%BE%23) — 32.5万 · 新
17. [韩裔演员金大贤质问纽约市长](https://s.weibo.com/weibo?q=%23%E9%9F%A9%E8%A3%94%E6%BC%94%E5%91%98%E9%87%91%E5%A4%A7%E8%B4%A4%E8%B4%A8%E9%97%AE%E7%BA%BD%E7%BA%A6%E5%B8%82%E9%95%BF%23) — 26.3万 · 新
18. [袁姗姗两次借钱帮孙坚渡难关](https://s.weibo.com/weibo?q=%23%E8%A2%81%E5%A7%97%E5%A7%97%E4%B8%A4%E6%AC%A1%E5%80%9F%E9%92%B1%E5%B8%AE%E5%AD%99%E5%9D%9A%E6%B8%A1%E9%9A%BE%E5%85%B3%23) — 22.2万
19. [黑momo九点爆料是假的](https://s.weibo.com/weibo?q=%E9%BB%91momo%E4%B9%9D%E7%82%B9%E7%88%86%E6%96%99%E6%98%AF%E5%81%87%E7%9A%84) — 21.7万
20. [特斯拉特别委员会解散](https://s.weibo.com/weibo?q=%23%E7%89%B9%E6%96%AF%E6%8B%89%E7%89%B9%E5%88%AB%E5%A7%94%E5%91%98%E4%BC%9A%E8%A7%A3%E6%95%A3%23) — 21.6万 · 新
21. [陈赫家里到处漏水只有健身房不漏](https://s.weibo.com/weibo?q=%23%E9%99%88%E8%B5%AB%E5%AE%B6%E9%87%8C%E5%88%B0%E5%A4%84%E6%BC%8F%E6%B0%B4%E5%8F%AA%E6%9C%89%E5%81%A5%E8%BA%AB%E6%88%BF%E4%B8%8D%E6%BC%8F%23) — 20.4万 · 新
22. [月经出现6个变化要格外警惕](https://s.weibo.com/weibo?q=%23%E6%9C%88%E7%BB%8F%E5%87%BA%E7%8E%B06%E4%B8%AA%E5%8F%98%E5%8C%96%E8%A6%81%E6%A0%BC%E5%A4%96%E8%AD%A6%E6%83%95%23) — 19.7万
23. [喝有糖可乐的才是真赢家](https://s.weibo.com/weibo?q=%E5%96%9D%E6%9C%89%E7%B3%96%E5%8F%AF%E4%B9%90%E7%9A%84%E6%89%8D%E6%98%AF%E7%9C%9F%E8%B5%A2%E5%AE%B6) — 18.7万 · 新
24. [厉娜](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C) — 18.5万 · 新
25. [黄金又有重磅信号](https://s.weibo.com/weibo?q=%23%E9%BB%84%E9%87%91%E5%8F%88%E6%9C%89%E9%87%8D%E7%A3%85%E4%BF%A1%E5%8F%B7%23) — 18.3万
26. [纽约地铁黑人男子用木棍打韩国人](https://s.weibo.com/weibo?q=%23%E7%BA%BD%E7%BA%A6%E5%9C%B0%E9%93%81%E9%BB%91%E4%BA%BA%E7%94%B7%E5%AD%90%E7%94%A8%E6%9C%A8%E6%A3%8D%E6%89%93%E9%9F%A9%E5%9B%BD%E4%BA%BA%23) — 17.4万
27. [白小纯引导粉丝切勿吵架攻击他人](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%BC%95%E5%AF%BC%E7%B2%89%E4%B8%9D%E5%88%87%E5%8B%BF%E5%90%B5%E6%9E%B6%E6%94%BB%E5%87%BB%E4%BB%96%E4%BA%BA%23) — 17.4万 · 新
28. [新聊斋](https://s.weibo.com/weibo?q=%E6%96%B0%E8%81%8A%E6%96%8B) — 17.4万
29. [信号2](https://s.weibo.com/weibo?q=%E4%BF%A1%E5%8F%B72) — 17.4万 · 剧集
30. [外媒称英伟达考虑向中国台湾出货](https://s.weibo.com/weibo?q=%23%E5%A4%96%E5%AA%92%E7%A7%B0%E8%8B%B1%E4%BC%9F%E8%BE%BE%E8%80%83%E8%99%91%E5%90%91%E4%B8%AD%E5%9B%BD%E5%8F%B0%E6%B9%BE%E5%87%BA%E8%B4%A7%23) — 17.4万 · 新
31. [A股定心丸来了](https://s.weibo.com/weibo?q=%23A%E8%82%A1%E5%AE%9A%E5%BF%83%E4%B8%B8%E6%9D%A5%E4%BA%86%23) — 17.4万
32. [偶遇杨幂买黄金](https://s.weibo.com/weibo?q=%E5%81%B6%E9%81%87%E6%9D%A8%E5%B9%82%E4%B9%B0%E9%BB%84%E9%87%91) — 17.3万
33. [男子轻生威胁讨薪反被怂恿喝药死得快](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E8%BD%BB%E7%94%9F%E5%A8%81%E8%83%81%E8%AE%A8%E8%96%AA%E5%8F%8D%E8%A2%AB%E6%80%82%E6%81%BF%E5%96%9D%E8%8D%AF%E6%AD%BB%E5%BE%97%E5%BF%AB%23) — 17.2万 · 新
34. [白小纯商务](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%95%86%E5%8A%A1) — 17.2万
35. [刘宇宁直播删回放引热议](https://s.weibo.com/weibo?q=%23%E5%88%98%E5%AE%87%E5%AE%81%E7%9B%B4%E6%92%AD%E5%88%A0%E5%9B%9E%E6%94%BE%E5%BC%95%E7%83%AD%E8%AE%AE%23) — 17.1万 · 新
36. [杨紫商务资源](https://s.weibo.com/weibo?q=%E6%9D%A8%E7%B4%AB%E5%95%86%E5%8A%A1%E8%B5%84%E6%BA%90) — 15.6万 · 新
37. [测测你的大脑能不能反转箭头](https://s.weibo.com/weibo?q=%23%E6%B5%8B%E6%B5%8B%E4%BD%A0%E7%9A%84%E5%A4%A7%E8%84%91%E8%83%BD%E4%B8%8D%E8%83%BD%E5%8F%8D%E8%BD%AC%E7%AE%AD%E5%A4%B4%23) — 15.5万 · 新
38. [男子不满切菜方式55刀砍死妻子](https://s.weibo.com/weibo?q=%23%E7%94%B7%E5%AD%90%E4%B8%8D%E6%BB%A1%E5%88%87%E8%8F%9C%E6%96%B9%E5%BC%8F55%E5%88%80%E7%A0%8D%E6%AD%BB%E5%A6%BB%E5%AD%90%23) — 15.2万
39. [汪峰跟每一任女朋友都这么和谐](https://s.weibo.com/weibo?q=%23%E6%B1%AA%E5%B3%B0%E8%B7%9F%E6%AF%8F%E4%B8%80%E4%BB%BB%E5%A5%B3%E6%9C%8B%E5%8F%8B%E9%83%BD%E8%BF%99%E4%B9%88%E5%92%8C%E8%B0%90%23) — 14.6万
40. [艺考 剪睫毛](https://s.weibo.com/weibo?q=%E8%89%BA%E8%80%83+%E5%89%AA%E7%9D%AB%E6%AF%9B) — 13.9万
41. [体坛](https://s.weibo.com/weibo?q=%E4%BD%93%E5%9D%9B) — 13.6万
42. [殴打梁杰财的12岁少年今年已被捕六次](https://s.weibo.com/weibo?q=%23%E6%AE%B4%E6%89%93%E6%A2%81%E6%9D%B0%E8%B4%A2%E7%9A%8412%E5%B2%81%E5%B0%91%E5%B9%B4%E4%BB%8A%E5%B9%B4%E5%B7%B2%E8%A2%AB%E6%8D%95%E5%85%AD%E6%AC%A1%23) — 13万
43. [许飞闻路边摊引争议](https://s.weibo.com/weibo?q=%23%E8%AE%B8%E9%A3%9E%E9%97%BB%E8%B7%AF%E8%BE%B9%E6%91%8A%E5%BC%95%E4%BA%89%E8%AE%AE%23) — 12.5万 · 综艺
44. [Suk说伞兵是老大的老大](https://s.weibo.com/weibo?q=%23Suk%E8%AF%B4%E4%BC%9E%E5%85%B5%E6%98%AF%E8%80%81%E5%A4%A7%E7%9A%84%E8%80%81%E5%A4%A7%23) — 12.2万 · 新
45. [独生女转走母亲57万遗产遭外婆起诉](https://s.weibo.com/weibo?q=%23%E7%8B%AC%E7%94%9F%E5%A5%B3%E8%BD%AC%E8%B5%B0%E6%AF%8D%E4%BA%B257%E4%B8%87%E9%81%97%E4%BA%A7%E9%81%AD%E5%A4%96%E5%A9%86%E8%B5%B7%E8%AF%89%23) — 12万 · 新
46. [赵丽颖说这波热度送姐妹](https://s.weibo.com/weibo?q=%23%E8%B5%B5%E4%B8%BD%E9%A2%96%E8%AF%B4%E8%BF%99%E6%B3%A2%E7%83%AD%E5%BA%A6%E9%80%81%E5%A7%90%E5%A6%B9%23) — 11.9万 · 综艺
47. [奥迪 长春工厂](https://s.weibo.com/weibo?q=%E5%A5%A5%E8%BF%AA+%E9%95%BF%E6%98%A5%E5%B7%A5%E5%8E%82) — 11.9万
48. [贾玲低调打磨新片](https://s.weibo.com/weibo?q=%23%E8%B4%BE%E7%8E%B2%E4%BD%8E%E8%B0%83%E6%89%93%E7%A3%A8%E6%96%B0%E7%89%87%23) — 11.8万 · 新
49. [海军官宣鹰击20可打击航母](https://s.weibo.com/weibo?q=%23%E6%B5%B7%E5%86%9B%E5%AE%98%E5%AE%A3%E9%B9%B0%E5%87%BB20%E5%8F%AF%E6%89%93%E5%87%BB%E8%88%AA%E6%AF%8D%23) — 11.7万 · 新
50. [孩子乙流反复发烧怎么办](https://s.weibo.com/weibo?q=%23%E5%AD%A9%E5%AD%90%E4%B9%99%E6%B5%81%E5%8F%8D%E5%A4%8D%E5%8F%91%E7%83%A7%E6%80%8E%E4%B9%88%E5%8A%9E%23) — 11.6万 · 新

### 抖音

1. [外交部强烈谴责巴基斯坦恐袭事件](https://www.douyin.com/search/%E5%A4%96%E4%BA%A4%E9%83%A8%E5%BC%BA%E7%83%88%E8%B0%B4%E8%B4%A3%E5%B7%B4%E5%9F%BA%E6%96%AF%E5%9D%A6%E6%81%90%E8%A2%AD%E4%BA%8B%E4%BB%B6) — 1215.8万
2. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 1175万
3. [这堂青春课跨越百年而来](https://www.douyin.com/search/%E8%BF%99%E5%A0%82%E9%9D%92%E6%98%A5%E8%AF%BE%E8%B7%A8%E8%B6%8A%E7%99%BE%E5%B9%B4%E8%80%8C%E6%9D%A5) — 1138.4万
4. [2026我的旅途之最](https://www.douyin.com/search/2026%E6%88%91%E7%9A%84%E6%97%85%E9%80%94%E4%B9%8B%E6%9C%80) — 1070.5万
5. [程鑫凯100:58战胜尼克杨](https://www.douyin.com/search/%E7%A8%8B%E9%91%AB%E5%87%AF100:58%E6%88%98%E8%83%9C%E5%B0%BC%E5%85%8B%E6%9D%A8) — 1068.4万
6. [南北方就这样在两个季节](https://www.douyin.com/search/%E5%8D%97%E5%8C%97%E6%96%B9%E5%B0%B1%E8%BF%99%E6%A0%B7%E5%9C%A8%E4%B8%A4%E4%B8%AA%E5%AD%A3%E8%8A%82) — 943.6万
7. [爸妈勇闯后浪秘密基地](https://www.douyin.com/search/%E7%88%B8%E5%A6%88%E5%8B%87%E9%97%AF%E5%90%8E%E6%B5%AA%E7%A7%98%E5%AF%86%E5%9F%BA%E5%9C%B0) — 929万
8. [木子和溜溜回归了](https://www.douyin.com/search/%E6%9C%A8%E5%AD%90%E5%92%8C%E6%BA%9C%E6%BA%9C%E5%9B%9E%E5%BD%92%E4%BA%86) — 928.8万
9. [用破古西坡哟打开冬日穿搭](https://www.douyin.com/search/%E7%94%A8%E7%A0%B4%E5%8F%A4%E8%A5%BF%E5%9D%A1%E5%93%9F%E6%89%93%E5%BC%80%E5%86%AC%E6%97%A5%E7%A9%BF%E6%90%AD) — 925.9万
10. [请选择你的冬日本命旅行](https://www.douyin.com/search/%E8%AF%B7%E9%80%89%E6%8B%A9%E4%BD%A0%E7%9A%84%E5%86%AC%E6%97%A5%E6%9C%AC%E5%91%BD%E6%97%85%E8%A1%8C) — 915.7万
11. [雪中悍刀行动画定档](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E5%AE%9A%E6%A1%A3) — 913.7万
12. [国家数据集团发布严正声明](https://www.douyin.com/search/%E5%9B%BD%E5%AE%B6%E6%95%B0%E6%8D%AE%E9%9B%86%E5%9B%A2%E5%8F%91%E5%B8%83%E4%B8%A5%E6%AD%A3%E5%A3%B0%E6%98%8E) — 913.3万
13. [我曾想一路的往上高飞](https://www.douyin.com/search/%E6%88%91%E6%9B%BE%E6%83%B3%E4%B8%80%E8%B7%AF%E7%9A%84%E5%BE%80%E4%B8%8A%E9%AB%98%E9%A3%9E) — 909.2万
14. [许昕现身甲亢哥直播间互动](https://www.douyin.com/search/%E8%AE%B8%E6%98%95%E7%8E%B0%E8%BA%AB%E7%94%B2%E4%BA%A2%E5%93%A5%E7%9B%B4%E6%92%AD%E9%97%B4%E4%BA%92%E5%8A%A8) — 905.6万
15. [圣诞出片穿搭来了](https://www.douyin.com/search/%E5%9C%A3%E8%AF%9E%E5%87%BA%E7%89%87%E7%A9%BF%E6%90%AD%E6%9D%A5%E4%BA%86) — 903.5万
16. [终于等到李荣浩版我不难过](https://www.douyin.com/search/%E7%BB%88%E4%BA%8E%E7%AD%89%E5%88%B0%E6%9D%8E%E8%8D%A3%E6%B5%A9%E7%89%88%E6%88%91%E4%B8%8D%E9%9A%BE%E8%BF%87) — 899.7万
17. [国乒夺冠后集体打包熊猫玩偶](https://www.douyin.com/search/%E5%9B%BD%E4%B9%92%E5%A4%BA%E5%86%A0%E5%90%8E%E9%9B%86%E4%BD%93%E6%89%93%E5%8C%85%E7%86%8A%E7%8C%AB%E7%8E%A9%E5%81%B6) — 898.4万
18. [特朗普回应中国厨师被殴身亡](https://www.douyin.com/search/%E7%89%B9%E6%9C%97%E6%99%AE%E5%9B%9E%E5%BA%94%E4%B8%AD%E5%9B%BD%E5%8E%A8%E5%B8%88%E8%A2%AB%E6%AE%B4%E8%BA%AB%E4%BA%A1) — 888.6万
19. [陈赫回应在五哈里被拆家](https://www.douyin.com/search/%E9%99%88%E8%B5%AB%E5%9B%9E%E5%BA%94%E5%9C%A8%E4%BA%94%E5%93%88%E9%87%8C%E8%A2%AB%E6%8B%86%E5%AE%B6) — 887.9万
20. [上海男篮裁掉拉塞尔](https://www.douyin.com/search/%E4%B8%8A%E6%B5%B7%E7%94%B7%E7%AF%AE%E8%A3%81%E6%8E%89%E6%8B%89%E5%A1%9E%E5%B0%94) — 886.2万
21. [古早滤镜氛围感的神](https://www.douyin.com/search/%E5%8F%A4%E6%97%A9%E6%BB%A4%E9%95%9C%E6%B0%9B%E5%9B%B4%E6%84%9F%E7%9A%84%E7%A5%9E) — 884.1万
22. [最近掉发好严重](https://www.douyin.com/search/%E6%9C%80%E8%BF%91%E6%8E%89%E5%8F%91%E5%A5%BD%E4%B8%A5%E9%87%8D) — 874.5万
23. [那威遗体告别仪式在京举行](https://www.douyin.com/search/%E9%82%A3%E5%A8%81%E9%81%97%E4%BD%93%E5%91%8A%E5%88%AB%E4%BB%AA%E5%BC%8F%E5%9C%A8%E4%BA%AC%E4%B8%BE%E8%A1%8C) — 867.4万
24. [你的世界不缺我吗 好可惜](https://www.douyin.com/search/%E4%BD%A0%E7%9A%84%E4%B8%96%E7%95%8C%E4%B8%8D%E7%BC%BA%E6%88%91%E5%90%97%20%E5%A5%BD%E5%8F%AF%E6%83%9C) — 819.9万
25. [这个男明星神图单发系列夯爆了](https://www.douyin.com/search/%E8%BF%99%E4%B8%AA%E7%94%B7%E6%98%8E%E6%98%9F%E7%A5%9E%E5%9B%BE%E5%8D%95%E5%8F%91%E7%B3%BB%E5%88%97%E5%A4%AF%E7%88%86%E4%BA%86) — 802.4万
26. [初雪当然要记录啊](https://www.douyin.com/search/%E5%88%9D%E9%9B%AA%E5%BD%93%E7%84%B6%E8%A6%81%E8%AE%B0%E5%BD%95%E5%95%8A) — 799.8万
27. [马拉松选手向志愿者喷吐口水被罚](https://www.douyin.com/search/%E9%A9%AC%E6%8B%89%E6%9D%BE%E9%80%89%E6%89%8B%E5%90%91%E5%BF%97%E6%84%BF%E8%80%85%E5%96%B7%E5%90%90%E5%8F%A3%E6%B0%B4%E8%A2%AB%E7%BD%9A) — 799.6万
28. [宝石老舅把尖叫之夜变成点兵现场](https://www.douyin.com/search/%E5%AE%9D%E7%9F%B3%E8%80%81%E8%88%85%E6%8A%8A%E5%B0%96%E5%8F%AB%E4%B9%8B%E5%A4%9C%E5%8F%98%E6%88%90%E7%82%B9%E5%85%B5%E7%8E%B0%E5%9C%BA) — 789.2万
29. [甲亢哥的三折叠从海里回来了](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E7%9A%84%E4%B8%89%E6%8A%98%E5%8F%A0%E4%BB%8E%E6%B5%B7%E9%87%8C%E5%9B%9E%E6%9D%A5%E4%BA%86) — 782.6万
30. [甲亢哥卤鹅哥上海重逢](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%8D%A4%E9%B9%85%E5%93%A5%E4%B8%8A%E6%B5%B7%E9%87%8D%E9%80%A2) — 780.6万
31. [虞书欣云初令台词感染力](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E4%BA%91%E5%88%9D%E4%BB%A4%E5%8F%B0%E8%AF%8D%E6%84%9F%E6%9F%93%E5%8A%9B) — 779.7万
32. [守望先锋猪猪侠联动](https://www.douyin.com/search/%E5%AE%88%E6%9C%9B%E5%85%88%E9%94%8B%E7%8C%AA%E7%8C%AA%E4%BE%A0%E8%81%94%E5%8A%A8) — 777.8万
33. [必须找个图配金志文的硬曲小熊](https://www.douyin.com/search/%E5%BF%85%E9%A1%BB%E6%89%BE%E4%B8%AA%E5%9B%BE%E9%85%8D%E9%87%91%E5%BF%97%E6%96%87%E7%9A%84%E7%A1%AC%E6%9B%B2%E5%B0%8F%E7%86%8A) — 777.6万
34. [沉浸式感受青稚氛围感变装](https://www.douyin.com/search/%E6%B2%89%E6%B5%B8%E5%BC%8F%E6%84%9F%E5%8F%97%E9%9D%92%E7%A8%9A%E6%B0%9B%E5%9B%B4%E6%84%9F%E5%8F%98%E8%A3%85) — 776.2万
35. [冬天的第一个超大大大草莓桶](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E7%9A%84%E7%AC%AC%E4%B8%80%E4%B8%AA%E8%B6%85%E5%A4%A7%E5%A4%A7%E5%A4%A7%E8%8D%89%E8%8E%93%E6%A1%B6) — 776.1万
36. [想走还是想留](https://www.douyin.com/search/%E6%83%B3%E8%B5%B0%E8%BF%98%E6%98%AF%E6%83%B3%E7%95%99) — 775.7万
37. [蜘蛛侠超越宇宙首支预告](https://www.douyin.com/search/%E8%9C%98%E8%9B%9B%E4%BE%A0%E8%B6%85%E8%B6%8A%E5%AE%87%E5%AE%99%E9%A6%96%E6%94%AF%E9%A2%84%E5%91%8A) — 775.3万
38. [潮汕XL版鱼丸名不虚传](https://www.douyin.com/search/%E6%BD%AE%E6%B1%95XL%E7%89%88%E9%B1%BC%E4%B8%B8%E5%90%8D%E4%B8%8D%E8%99%9A%E4%BC%A0) — 773.4万
39. [给你找的正缘还满意吗闺蜜](https://www.douyin.com/search/%E7%BB%99%E4%BD%A0%E6%89%BE%E7%9A%84%E6%AD%A3%E7%BC%98%E8%BF%98%E6%BB%A1%E6%84%8F%E5%90%97%E9%97%BA%E8%9C%9C) — 771.7万
40. [热乎乎的美味在民间](https://www.douyin.com/search/%E7%83%AD%E4%B9%8E%E4%B9%8E%E7%9A%84%E7%BE%8E%E5%91%B3%E5%9C%A8%E6%B0%91%E9%97%B4) — 771.3万
41. [荡秋千一不小心打破了纪录](https://www.douyin.com/search/%E8%8D%A1%E7%A7%8B%E5%8D%83%E4%B8%80%E4%B8%8D%E5%B0%8F%E5%BF%83%E6%89%93%E7%A0%B4%E4%BA%86%E7%BA%AA%E5%BD%95) — 771万
42. [姜乘澜高智姐感妆容拆解](https://www.douyin.com/search/%E5%A7%9C%E4%B9%98%E6%BE%9C%E9%AB%98%E6%99%BA%E5%A7%90%E6%84%9F%E5%A6%86%E5%AE%B9%E6%8B%86%E8%A7%A3) — 770.6万
43. [低饱和淡人一周穿搭分享](https://www.douyin.com/search/%E4%BD%8E%E9%A5%B1%E5%92%8C%E6%B7%A1%E4%BA%BA%E4%B8%80%E5%91%A8%E7%A9%BF%E6%90%AD%E5%88%86%E4%BA%AB) — 770.6万
44. [牙克石糖葫芦树开启宠客模式](https://www.douyin.com/search/%E7%89%99%E5%85%8B%E7%9F%B3%E7%B3%96%E8%91%AB%E8%8A%A6%E6%A0%91%E5%BC%80%E5%90%AF%E5%AE%A0%E5%AE%A2%E6%A8%A1%E5%BC%8F) — 770.2万
45. [当我试图在厨房帮忙](https://www.douyin.com/search/%E5%BD%93%E6%88%91%E8%AF%95%E5%9B%BE%E5%9C%A8%E5%8E%A8%E6%88%BF%E5%B8%AE%E5%BF%99) — 770.1万
46. [木薯桃胶炖奶大PK](https://www.douyin.com/search/%E6%9C%A8%E8%96%AF%E6%A1%83%E8%83%B6%E7%82%96%E5%A5%B6%E5%A4%A7PK) — 770万
47. [深圳洲同学party太夯了](https://www.douyin.com/search/%E6%B7%B1%E5%9C%B3%E6%B4%B2%E5%90%8C%E5%AD%A6party%E5%A4%AA%E5%A4%AF%E4%BA%86) — 769.8万
48. [英媒称曼城将被扣207分](https://www.douyin.com/search/%E8%8B%B1%E5%AA%92%E7%A7%B0%E6%9B%BC%E5%9F%8E%E5%B0%86%E8%A2%AB%E6%89%A3207%E5%88%86) — 769.7万
49. [绿龙战胜MOUZ](https://www.douyin.com/search/%E7%BB%BF%E9%BE%99%E6%88%98%E8%83%9CMOUZ) — 769.7万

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
