# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-11 08:43**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [中央定调生育政策](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%A4%AE%E5%AE%9A%E8%B0%83%E7%94%9F%E8%82%B2%E6%94%BF%E7%AD%96%23) — 255.7万 · 热
2. [爱吃苹果糖的人天塌了](https://s.weibo.com/weibo?q=%23%E7%88%B1%E5%90%83%E8%8B%B9%E6%9E%9C%E7%B3%96%E7%9A%84%E4%BA%BA%E5%A4%A9%E5%A1%8C%E4%BA%86%23) — 108.1万 · 热
3. [中国制造持续向新向优](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E5%9B%BD%E5%88%B6%E9%80%A0%E6%8C%81%E7%BB%AD%E5%90%91%E6%96%B0%E5%90%91%E4%BC%98%23) — 107.8万
4. [美股](https://s.weibo.com/weibo?q=%E7%BE%8E%E8%82%A1) — 107.5万 · 新
5. [妈妈嫉妒女儿过得好去看心理医生](https://s.weibo.com/weibo?q=%E5%A6%88%E5%A6%88%E5%AB%89%E5%A6%92%E5%A5%B3%E5%84%BF%E8%BF%87%E5%BE%97%E5%A5%BD%E5%8E%BB%E7%9C%8B%E5%BF%83%E7%90%86%E5%8C%BB%E7%94%9F) — 99.7万 · 新
6. [内塔尼亚胡正式下台](https://s.weibo.com/weibo?q=%23%E5%86%85%E5%A1%94%E5%B0%BC%E4%BA%9A%E8%83%A1%E6%AD%A3%E5%BC%8F%E4%B8%8B%E5%8F%B0%23) — 90.8万 · 新
7. [夫妻长期凌晨1点睡觉先后患癌](https://s.weibo.com/weibo?q=%23%E5%A4%AB%E5%A6%BB%E9%95%BF%E6%9C%9F%E5%87%8C%E6%99%A81%E7%82%B9%E7%9D%A1%E8%A7%89%E5%85%88%E5%90%8E%E6%82%A3%E7%99%8C%23) — 62.6万 · 热
8. [许飞在机场大厅哭到凌晨1点](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E%E5%9C%A8%E6%9C%BA%E5%9C%BA%E5%A4%A7%E5%8E%85%E5%93%AD%E5%88%B0%E5%87%8C%E6%99%A81%E7%82%B9) — 42.9万
9. [玛莎拉蒂纯电挂尊界标](https://s.weibo.com/weibo?q=%E7%8E%9B%E8%8E%8E%E6%8B%89%E8%92%82%E7%BA%AF%E7%94%B5%E6%8C%82%E5%B0%8A%E7%95%8C%E6%A0%87) — 38.7万
10. [谭松韵兰香如故](https://s.weibo.com/weibo?q=%E8%B0%AD%E6%9D%BE%E9%9F%B5%E5%85%B0%E9%A6%99%E5%A6%82%E6%95%85) — 25.9万 · 新
11. [被解聘教师签名写无所畏惧就没软肋](https://s.weibo.com/weibo?q=%23%E8%A2%AB%E8%A7%A3%E8%81%98%E6%95%99%E5%B8%88%E7%AD%BE%E5%90%8D%E5%86%99%E6%97%A0%E6%89%80%E7%95%8F%E6%83%A7%E5%B0%B1%E6%B2%A1%E8%BD%AF%E8%82%8B%23) — 25.9万 · 新
12. [虞书欣 宋亚轩](https://s.weibo.com/weibo?q=%E8%99%9E%E4%B9%A6%E6%AC%A3+%E5%AE%8B%E4%BA%9A%E8%BD%A9) — 25.8万
13. [许飞单方面和厉娜断联了](https://s.weibo.com/weibo?q=%23%E8%AE%B8%E9%A3%9E%E5%8D%95%E6%96%B9%E9%9D%A2%E5%92%8C%E5%8E%89%E5%A8%9C%E6%96%AD%E8%81%94%E4%BA%86%23) — 25.7万 · 热
14. [白鹿陈哲远这是喝了多少](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E9%99%88%E5%93%B2%E8%BF%9C%E8%BF%99%E6%98%AF%E5%96%9D%E4%BA%86%E5%A4%9A%E5%B0%91%23) — 25.6万 · 新
15. [曝iPhone20Pro有4款机型](https://s.weibo.com/weibo?q=%E6%9B%9DiPhone20Pro%E6%9C%894%E6%AC%BE%E6%9C%BA%E5%9E%8B) — 25.5万
16. [互扇事件后老师还敢管吗](https://s.weibo.com/weibo?q=%23%E4%BA%92%E6%89%87%E4%BA%8B%E4%BB%B6%E5%90%8E%E8%80%81%E5%B8%88%E8%BF%98%E6%95%A2%E7%AE%A1%E5%90%97%23) — 25.4万
17. [很多人存一笔钱就不上班了](https://s.weibo.com/weibo?q=%E5%BE%88%E5%A4%9A%E4%BA%BA%E5%AD%98%E4%B8%80%E7%AC%94%E9%92%B1%E5%B0%B1%E4%B8%8D%E4%B8%8A%E7%8F%AD%E4%BA%86) — 25.3万
18. [艾森科特宣誓就任以色列总理](https://s.weibo.com/weibo?q=%23%E8%89%BE%E6%A3%AE%E7%A7%91%E7%89%B9%E5%AE%A3%E8%AA%93%E5%B0%B1%E4%BB%BB%E4%BB%A5%E8%89%B2%E5%88%97%E6%80%BB%E7%90%86%23) — 25.3万 · 新
19. [甲亢哥被中国机器人复刻动作](https://s.weibo.com/weibo?q=%E7%94%B2%E4%BA%A2%E5%93%A5%E8%A2%AB%E4%B8%AD%E5%9B%BD%E6%9C%BA%E5%99%A8%E4%BA%BA%E5%A4%8D%E5%88%BB%E5%8A%A8%E4%BD%9C) — 19.4万
20. [剧集十日终焉](https://s.weibo.com/weibo?q=%E5%89%A7%E9%9B%86%E5%8D%81%E6%97%A5%E7%BB%88%E7%84%89) — 19.4万 · 剧集
21. [师生互扇遭解聘别让老师不敢再管](https://s.weibo.com/weibo?q=%23%E5%B8%88%E7%94%9F%E4%BA%92%E6%89%87%E9%81%AD%E8%A7%A3%E8%81%98%E5%88%AB%E8%AE%A9%E8%80%81%E5%B8%88%E4%B8%8D%E6%95%A2%E5%86%8D%E7%AE%A1%23) — 19.3万
22. [生肉不能直接冲洗那怎么洗](https://s.weibo.com/weibo?q=%23%E7%94%9F%E8%82%89%E4%B8%8D%E8%83%BD%E7%9B%B4%E6%8E%A5%E5%86%B2%E6%B4%97%E9%82%A3%E6%80%8E%E4%B9%88%E6%B4%97%23) — 19.2万 · 新
23. [李现演我追星](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E7%8E%B0%E6%BC%94%E6%88%91%E8%BF%BD%E6%98%9F%23) — 19.2万 · 新
24. [适当提高退休人员基本养老金](https://s.weibo.com/weibo?q=%E9%80%82%E5%BD%93%E6%8F%90%E9%AB%98%E9%80%80%E4%BC%91%E4%BA%BA%E5%91%98%E5%9F%BA%E6%9C%AC%E5%85%BB%E8%80%81%E9%87%91) — 19.1万
25. [意识到真的有人被托举成这样](https://s.weibo.com/weibo?q=%23%E6%84%8F%E8%AF%86%E5%88%B0%E7%9C%9F%E7%9A%84%E6%9C%89%E4%BA%BA%E8%A2%AB%E6%89%98%E4%B8%BE%E6%88%90%E8%BF%99%E6%A0%B7%23) — 19万
26. [被报道后镇政府4小时还清44万欠款](https://s.weibo.com/weibo?q=%23%E8%A2%AB%E6%8A%A5%E9%81%93%E5%90%8E%E9%95%87%E6%94%BF%E5%BA%9C4%E5%B0%8F%E6%97%B6%E8%BF%98%E6%B8%8544%E4%B8%87%E6%AC%A0%E6%AC%BE%23) — 19万
27. [孟子义从九月不吃猪肉两年没碰牛肉](https://s.weibo.com/weibo?q=%23%E5%AD%9F%E5%AD%90%E4%B9%89%E4%BB%8E%E4%B9%9D%E6%9C%88%E4%B8%8D%E5%90%83%E7%8C%AA%E8%82%89%E4%B8%A4%E5%B9%B4%E6%B2%A1%E7%A2%B0%E7%89%9B%E8%82%89%23) — 18.5万
28. [九尾告了白小纯粉丝](https://s.weibo.com/weibo?q=%23%E4%B9%9D%E5%B0%BE%E5%91%8A%E4%BA%86%E7%99%BD%E5%B0%8F%E7%BA%AF%E7%B2%89%E4%B8%9D%23) — 18.1万
29. [谍报上不封顶](https://s.weibo.com/weibo?q=%E8%B0%8D%E6%8A%A5%E4%B8%8A%E4%B8%8D%E5%B0%81%E9%A1%B6) — 18万 · 新
30. [王牌对王牌](https://s.weibo.com/weibo?q=%E7%8E%8B%E7%89%8C%E5%AF%B9%E7%8E%8B%E7%89%8C) — 18万 · 综艺
31. [预计明年房贷贴息力度加大](https://s.weibo.com/weibo?q=%23%E9%A2%84%E8%AE%A1%E6%98%8E%E5%B9%B4%E6%88%BF%E8%B4%B7%E8%B4%B4%E6%81%AF%E5%8A%9B%E5%BA%A6%E5%8A%A0%E5%A4%A7%23) — 18万 · 新
32. [大量印度人排队申请中国签证原因](https://s.weibo.com/weibo?q=%23%E5%A4%A7%E9%87%8F%E5%8D%B0%E5%BA%A6%E4%BA%BA%E6%8E%92%E9%98%9F%E7%94%B3%E8%AF%B7%E4%B8%AD%E5%9B%BD%E7%AD%BE%E8%AF%81%E5%8E%9F%E5%9B%A0%23) — 18万
33. [任达华晒孙颖莎陈幸同入场](https://s.weibo.com/weibo?q=%23%E4%BB%BB%E8%BE%BE%E5%8D%8E%E6%99%92%E5%AD%99%E9%A2%96%E8%8E%8E%E9%99%88%E5%B9%B8%E5%90%8C%E5%85%A5%E5%9C%BA%23) — 17.8万 · 新
34. [艾森科特能给以色列带来多大改变](https://s.weibo.com/weibo?q=%23%E8%89%BE%E6%A3%AE%E7%A7%91%E7%89%B9%E8%83%BD%E7%BB%99%E4%BB%A5%E8%89%B2%E5%88%97%E5%B8%A6%E6%9D%A5%E5%A4%9A%E5%A4%A7%E6%94%B9%E5%8F%98%23) — 16.4万 · 新
35. [史泽鲲辟谣](https://s.weibo.com/weibo?q=%23%E5%8F%B2%E6%B3%BD%E9%B2%B2%E8%BE%9F%E8%B0%A3%23) — 15.5万
36. [三甲医生提醒过冬不能省空调费](https://s.weibo.com/weibo?q=%23%E4%B8%89%E7%94%B2%E5%8C%BB%E7%94%9F%E6%8F%90%E9%86%92%E8%BF%87%E5%86%AC%E4%B8%8D%E8%83%BD%E7%9C%81%E7%A9%BA%E8%B0%83%E8%B4%B9%23) — 14.4万
37. [奥巴马夫妇曾15次为弗洛伊德发声](https://s.weibo.com/weibo?q=%23%E5%A5%A5%E5%B7%B4%E9%A9%AC%E5%A4%AB%E5%A6%87%E6%9B%BE15%E6%AC%A1%E4%B8%BA%E5%BC%97%E6%B4%9B%E4%BC%8A%E5%BE%B7%E5%8F%91%E5%A3%B0%23) — 14.1万 · 新
38. [坚持党政机关过紧日子](https://s.weibo.com/weibo?q=%23%E5%9D%9A%E6%8C%81%E5%85%9A%E6%94%BF%E6%9C%BA%E5%85%B3%E8%BF%87%E7%B4%A7%E6%97%A5%E5%AD%90%23) — 12.8万
39. [美股市值蒸发2.3万亿美元](https://s.weibo.com/weibo?q=%23%E7%BE%8E%E8%82%A1%E5%B8%82%E5%80%BC%E8%92%B8%E5%8F%912.3%E4%B8%87%E4%BA%BF%E7%BE%8E%E5%85%83%23) — 12.8万 · 新
40. [女子花11万打造庭院却撞款墓地](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E8%8A%B111%E4%B8%87%E6%89%93%E9%80%A0%E5%BA%AD%E9%99%A2%E5%8D%B4%E6%92%9E%E6%AC%BE%E5%A2%93%E5%9C%B0%23) — 12.7万 · 新
41. [妈妈带娃想给三千怕公婆不舒服](https://s.weibo.com/weibo?q=%E5%A6%88%E5%A6%88%E5%B8%A6%E5%A8%83%E6%83%B3%E7%BB%99%E4%B8%89%E5%8D%83%E6%80%95%E5%85%AC%E5%A9%86%E4%B8%8D%E8%88%92%E6%9C%8D) — 12.6万
42. [厉娜二专被龙丹妮否决](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C%E4%BA%8C%E4%B8%93%E8%A2%AB%E9%BE%99%E4%B8%B9%E5%A6%AE%E5%90%A6%E5%86%B3) — 11.9万 · 新
43. [熬夜对内分泌的破坏是毁灭性的](https://s.weibo.com/weibo?q=%23%E7%86%AC%E5%A4%9C%E5%AF%B9%E5%86%85%E5%88%86%E6%B3%8C%E7%9A%84%E7%A0%B4%E5%9D%8F%E6%98%AF%E6%AF%81%E7%81%AD%E6%80%A7%E7%9A%84%23) — 11.7万
44. [梓渝朱志鑫肖战年度星光人物TOP3](https://s.weibo.com/weibo?q=%23%E6%A2%93%E6%B8%9D%E6%9C%B1%E5%BF%97%E9%91%AB%E8%82%96%E6%88%98%E5%B9%B4%E5%BA%A6%E6%98%9F%E5%85%89%E4%BA%BA%E7%89%A9TOP3%23) — 11.5万 · 新
45. [宋亚轩下班看到粉丝举长灯牌的反应](https://s.weibo.com/weibo?q=%23%E5%AE%8B%E4%BA%9A%E8%BD%A9%E4%B8%8B%E7%8F%AD%E7%9C%8B%E5%88%B0%E7%B2%89%E4%B8%9D%E4%B8%BE%E9%95%BF%E7%81%AF%E7%89%8C%E7%9A%84%E5%8F%8D%E5%BA%94%23) — 11万 · 新
46. [叶舒华回怼网友](https://s.weibo.com/weibo?q=%23%E5%8F%B6%E8%88%92%E5%8D%8E%E5%9B%9E%E6%80%BC%E7%BD%91%E5%8F%8B%23) — 10万
47. [女子收420万彩礼离婚转移5套房](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E6%94%B6420%E4%B8%87%E5%BD%A9%E7%A4%BC%E7%A6%BB%E5%A9%9A%E8%BD%AC%E7%A7%BB5%E5%A5%97%E6%88%BF%23) — 9.5万
48. [娜扎冯佳晶的大恩人来了](https://s.weibo.com/weibo?q=%23%E5%A8%9C%E6%89%8E%E5%86%AF%E4%BD%B3%E6%99%B6%E7%9A%84%E5%A4%A7%E6%81%A9%E4%BA%BA%E6%9D%A5%E4%BA%86%23) — 9.3万 · 新
49. [白鹿陈哲远一起聚餐](https://s.weibo.com/weibo?q=%23%E7%99%BD%E9%B9%BF%E9%99%88%E5%93%B2%E8%BF%9C%E4%B8%80%E8%B5%B7%E8%81%9A%E9%A4%90%23) — 9.3万 · 新
50. [甲亢哥为了踹倒机器人累惨了](https://s.weibo.com/weibo?q=%23%E7%94%B2%E4%BA%A2%E5%93%A5%E4%B8%BA%E4%BA%86%E8%B8%B9%E5%80%92%E6%9C%BA%E5%99%A8%E4%BA%BA%E7%B4%AF%E6%83%A8%E4%BA%86%23) — 9.3万

### 抖音

1. [以色列新一届政府成立](https://www.douyin.com/search/%E4%BB%A5%E8%89%B2%E5%88%97%E6%96%B0%E4%B8%80%E5%B1%8A%E6%94%BF%E5%BA%9C%E6%88%90%E7%AB%8B) — 1192.3万
2. [美股三大指数全线下挫](https://www.douyin.com/search/%E7%BE%8E%E8%82%A1%E4%B8%89%E5%A4%A7%E6%8C%87%E6%95%B0%E5%85%A8%E7%BA%BF%E4%B8%8B%E6%8C%AB) — 1184.8万
3. [2026中国经济热词来了](https://www.douyin.com/search/2026%E4%B8%AD%E5%9B%BD%E7%BB%8F%E6%B5%8E%E7%83%AD%E8%AF%8D%E6%9D%A5%E4%BA%86) — 1161.3万
4. [发改委宣布油价本次不作调整](https://www.douyin.com/search/%E5%8F%91%E6%94%B9%E5%A7%94%E5%AE%A3%E5%B8%83%E6%B2%B9%E4%BB%B7%E6%9C%AC%E6%AC%A1%E4%B8%8D%E4%BD%9C%E8%B0%83%E6%95%B4) — 1113.8万
5. [内塔尼亚胡下台意味着什么](https://www.douyin.com/search/%E5%86%85%E5%A1%94%E5%B0%BC%E4%BA%9A%E8%83%A1%E4%B8%8B%E5%8F%B0%E6%84%8F%E5%91%B3%E7%9D%80%E4%BB%80%E4%B9%88) — 1054.1万
6. [用非遗好物接住新年好运](https://www.douyin.com/search/%E7%94%A8%E9%9D%9E%E9%81%97%E5%A5%BD%E7%89%A9%E6%8E%A5%E4%BD%8F%E6%96%B0%E5%B9%B4%E5%A5%BD%E8%BF%90) — 1049.4万
7. [大学英语四六级考前必看](https://www.douyin.com/search/%E5%A4%A7%E5%AD%A6%E8%8B%B1%E8%AF%AD%E5%9B%9B%E5%85%AD%E7%BA%A7%E8%80%83%E5%89%8D%E5%BF%85%E7%9C%8B) — 937.1万
8. [冬天一起去汤泉咕嘟咕嘟](https://www.douyin.com/search/%E5%86%AC%E5%A4%A9%E4%B8%80%E8%B5%B7%E5%8E%BB%E6%B1%A4%E6%B3%89%E5%92%95%E5%98%9F%E5%92%95%E5%98%9F) — 928.7万
9. [天津男篮终结对阵辽宁21连败](https://www.douyin.com/search/%E5%A4%A9%E6%B4%A5%E7%94%B7%E7%AF%AE%E7%BB%88%E7%BB%93%E5%AF%B9%E9%98%B5%E8%BE%BD%E5%AE%8121%E8%BF%9E%E8%B4%A5) — 922.8万
10. [这才是地方美食的实力](https://www.douyin.com/search/%E8%BF%99%E6%89%8D%E6%98%AF%E5%9C%B0%E6%96%B9%E7%BE%8E%E9%A3%9F%E7%9A%84%E5%AE%9E%E5%8A%9B) — 921.1万
11. [复仇者联盟5上海见面会](https://www.douyin.com/search/%E5%A4%8D%E4%BB%87%E8%80%85%E8%81%94%E7%9B%9F5%E4%B8%8A%E6%B5%B7%E8%A7%81%E9%9D%A2%E4%BC%9A) — 915万
12. [巴克莱预测美联储明年3月再加息](https://www.douyin.com/search/%E5%B7%B4%E5%85%8B%E8%8E%B1%E9%A2%84%E6%B5%8B%E7%BE%8E%E8%81%94%E5%82%A8%E6%98%8E%E5%B9%B43%E6%9C%88%E5%86%8D%E5%8A%A0%E6%81%AF) — 913.4万
13. [“学生盛饭被批监控”系AI生成](https://www.douyin.com/search/%E2%80%9C%E5%AD%A6%E7%94%9F%E7%9B%9B%E9%A5%AD%E8%A2%AB%E6%89%B9%E7%9B%91%E6%8E%A7%E2%80%9D%E7%B3%BBAI%E7%94%9F%E6%88%90) — 912.6万
14. [第十六届中国航展](https://www.douyin.com/search/%E7%AC%AC%E5%8D%81%E5%85%AD%E5%B1%8A%E4%B8%AD%E5%9B%BD%E8%88%AA%E5%B1%95) — 912.2万
15. [超大大大大迪拜软曲奇](https://www.douyin.com/search/%E8%B6%85%E5%A4%A7%E5%A4%A7%E5%A4%A7%E5%A4%A7%E8%BF%AA%E6%8B%9C%E8%BD%AF%E6%9B%B2%E5%A5%87) — 911.6万
16. [龙龙历险记遇到女版龙龙了](https://www.douyin.com/search/%E9%BE%99%E9%BE%99%E5%8E%86%E9%99%A9%E8%AE%B0%E9%81%87%E5%88%B0%E5%A5%B3%E7%89%88%E9%BE%99%E9%BE%99%E4%BA%86) — 907.6万
17. [英伟达回应黄仁勋降薪](https://www.douyin.com/search/%E8%8B%B1%E4%BC%9F%E8%BE%BE%E5%9B%9E%E5%BA%94%E9%BB%84%E4%BB%81%E5%8B%8B%E9%99%8D%E8%96%AA) — 904.2万
18. [羁绊带土卡卡西全技能爆料来了](https://www.douyin.com/search/%E7%BE%81%E7%BB%8A%E5%B8%A6%E5%9C%9F%E5%8D%A1%E5%8D%A1%E8%A5%BF%E5%85%A8%E6%8A%80%E8%83%BD%E7%88%86%E6%96%99%E6%9D%A5%E4%BA%86) — 901.5万
19. [抱着我什么话也别说](https://www.douyin.com/search/%E6%8A%B1%E7%9D%80%E6%88%91%E4%BB%80%E4%B9%88%E8%AF%9D%E4%B9%9F%E5%88%AB%E8%AF%B4) — 897.9万
20. [朱珠新剧阔太来时路揭秘](https://www.douyin.com/search/%E6%9C%B1%E7%8F%A0%E6%96%B0%E5%89%A7%E9%98%94%E5%A4%AA%E6%9D%A5%E6%97%B6%E8%B7%AF%E6%8F%AD%E7%A7%98) — 887.5万
21. [美术生先过这关调色挑战](https://www.douyin.com/search/%E7%BE%8E%E6%9C%AF%E7%94%9F%E5%85%88%E8%BF%87%E8%BF%99%E5%85%B3%E8%B0%83%E8%89%B2%E6%8C%91%E6%88%98) — 880.1万
22. [中央经济工作会议明确九大重点](https://www.douyin.com/search/%E4%B8%AD%E5%A4%AE%E7%BB%8F%E6%B5%8E%E5%B7%A5%E4%BD%9C%E4%BC%9A%E8%AE%AE%E6%98%8E%E7%A1%AE%E4%B9%9D%E5%A4%A7%E9%87%8D%E7%82%B9) — 877.9万
23. [天有多高手势舞](https://www.douyin.com/search/%E5%A4%A9%E6%9C%89%E5%A4%9A%E9%AB%98%E6%89%8B%E5%8A%BF%E8%88%9E) — 869.8万
24. [小米18标准版上手体验](https://www.douyin.com/search/%E5%B0%8F%E7%B1%B318%E6%A0%87%E5%87%86%E7%89%88%E4%B8%8A%E6%89%8B%E4%BD%93%E9%AA%8C) — 861.9万
25. [云初令背后玩脑筋进行曲](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E8%83%8C%E5%90%8E%E7%8E%A9%E8%84%91%E7%AD%8B%E8%BF%9B%E8%A1%8C%E6%9B%B2) — 854.7万
26. [被抖音年度报告看透了](https://www.douyin.com/search/%E8%A2%AB%E6%8A%96%E9%9F%B3%E5%B9%B4%E5%BA%A6%E6%8A%A5%E5%91%8A%E7%9C%8B%E9%80%8F%E4%BA%86) — 848.4万
27. [吴健演完两部剧当了16年兵](https://www.douyin.com/search/%E5%90%B4%E5%81%A5%E6%BC%94%E5%AE%8C%E4%B8%A4%E9%83%A8%E5%89%A7%E5%BD%93%E4%BA%8616%E5%B9%B4%E5%85%B5) — 842.6万
28. [王者体验服上线修仙模式](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E4%BD%93%E9%AA%8C%E6%9C%8D%E4%B8%8A%E7%BA%BF%E4%BF%AE%E4%BB%99%E6%A8%A1%E5%BC%8F) — 815.8万
29. [甲亢哥挑战全球跑步最快机器人](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E6%8C%91%E6%88%98%E5%85%A8%E7%90%83%E8%B7%91%E6%AD%A5%E6%9C%80%E5%BF%AB%E6%9C%BA%E5%99%A8%E4%BA%BA) — 798.1万
30. [美媒公布画面还原梁杰财被害经过](https://www.douyin.com/search/%E7%BE%8E%E5%AA%92%E5%85%AC%E5%B8%83%E7%94%BB%E9%9D%A2%E8%BF%98%E5%8E%9F%E6%A2%81%E6%9D%B0%E8%B4%A2%E8%A2%AB%E5%AE%B3%E7%BB%8F%E8%BF%87) — 782.8万
31. [被此刻的生活这一帧戳痛](https://www.douyin.com/search/%E8%A2%AB%E6%AD%A4%E5%88%BB%E7%9A%84%E7%94%9F%E6%B4%BB%E8%BF%99%E4%B8%80%E5%B8%A7%E6%88%B3%E7%97%9B) — 781.3万
32. [你放心我根本没有被杨洋迷倒](https://www.douyin.com/search/%E4%BD%A0%E6%94%BE%E5%BF%83%E6%88%91%E6%A0%B9%E6%9C%AC%E6%B2%A1%E6%9C%89%E8%A2%AB%E6%9D%A8%E6%B4%8B%E8%BF%B7%E5%80%92) — 778.6万
33. [韩系少女感穿搭好明媚](https://www.douyin.com/search/%E9%9F%A9%E7%B3%BB%E5%B0%91%E5%A5%B3%E6%84%9F%E7%A9%BF%E6%90%AD%E5%A5%BD%E6%98%8E%E5%AA%9A) — 778万
34. [现代化养猪厂长啥样](https://www.douyin.com/search/%E7%8E%B0%E4%BB%A3%E5%8C%96%E5%85%BB%E7%8C%AA%E5%8E%82%E9%95%BF%E5%95%A5%E6%A0%B7) — 777.5万
35. [别找了是我拿了魔仙彩石](https://www.douyin.com/search/%E5%88%AB%E6%89%BE%E4%BA%86%E6%98%AF%E6%88%91%E6%8B%BF%E4%BA%86%E9%AD%94%E4%BB%99%E5%BD%A9%E7%9F%B3) — 777.2万
36. [胸肌给我震起来舞蹈挑战](https://www.douyin.com/search/%E8%83%B8%E8%82%8C%E7%BB%99%E6%88%91%E9%9C%87%E8%B5%B7%E6%9D%A5%E8%88%9E%E8%B9%88%E6%8C%91%E6%88%98) — 777.1万
37. [复联5影迷盛典初代三巨头重聚](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E5%BD%B1%E8%BF%B7%E7%9B%9B%E5%85%B8%E5%88%9D%E4%BB%A3%E4%B8%89%E5%B7%A8%E5%A4%B4%E9%87%8D%E8%81%9A) — 776.8万
38. [初音未来新曲定档12月11日](https://www.douyin.com/search/%E5%88%9D%E9%9F%B3%E6%9C%AA%E6%9D%A5%E6%96%B0%E6%9B%B2%E5%AE%9A%E6%A1%A312%E6%9C%8811%E6%97%A5) — 776.4万
39. [云初令抖音热门剧集](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E6%8A%96%E9%9F%B3%E7%83%AD%E9%97%A8%E5%89%A7%E9%9B%86) — 774.7万
40. [云初令萌娃助攻父母爱情](https://www.douyin.com/search/%E4%BA%91%E5%88%9D%E4%BB%A4%E8%90%8C%E5%A8%83%E5%8A%A9%E6%94%BB%E7%88%B6%E6%AF%8D%E7%88%B1%E6%83%85) — 774.2万
41. [三角洲纵横巅峰赛即将上线](https://www.douyin.com/search/%E4%B8%89%E8%A7%92%E6%B4%B2%E7%BA%B5%E6%A8%AA%E5%B7%85%E5%B3%B0%E8%B5%9B%E5%8D%B3%E5%B0%86%E4%B8%8A%E7%BA%BF) — 772.5万
42. [甲亢哥宋城逛得看花了眼](https://www.douyin.com/search/%E7%94%B2%E4%BA%A2%E5%93%A5%E5%AE%8B%E5%9F%8E%E9%80%9B%E5%BE%97%E7%9C%8B%E8%8A%B1%E4%BA%86%E7%9C%BC) — 772.4万
43. [复联5影迷影院仪式感拉满](https://www.douyin.com/search/%E5%A4%8D%E8%81%945%E5%BD%B1%E8%BF%B7%E5%BD%B1%E9%99%A2%E4%BB%AA%E5%BC%8F%E6%84%9F%E6%8B%89%E6%BB%A1) — 771.5万
44. [圣诞抽象穿搭大赏](https://www.douyin.com/search/%E5%9C%A3%E8%AF%9E%E6%8A%BD%E8%B1%A1%E7%A9%BF%E6%90%AD%E5%A4%A7%E8%B5%8F) — 771.3万
45. [吴克群陪失独家庭好好告别](https://www.douyin.com/search/%E5%90%B4%E5%85%8B%E7%BE%A4%E9%99%AA%E5%A4%B1%E7%8B%AC%E5%AE%B6%E5%BA%AD%E5%A5%BD%E5%A5%BD%E5%91%8A%E5%88%AB) — 770.8万
46. [今年短剧演的是普通人哭的是我](https://www.douyin.com/search/%E4%BB%8A%E5%B9%B4%E7%9F%AD%E5%89%A7%E6%BC%94%E7%9A%84%E6%98%AF%E6%99%AE%E9%80%9A%E4%BA%BA%E5%93%AD%E7%9A%84%E6%98%AF%E6%88%91) — 770.5万
47. [暖fufu家居服睡衣主理人报到](https://www.douyin.com/search/%E6%9A%96fufu%E5%AE%B6%E5%B1%85%E6%9C%8D%E7%9D%A1%E8%A1%A3%E4%B8%BB%E7%90%86%E4%BA%BA%E6%8A%A5%E5%88%B0) — 770.1万
48. [美国队长有自己的上海落地签](https://www.douyin.com/search/%E7%BE%8E%E5%9B%BD%E9%98%9F%E9%95%BF%E6%9C%89%E8%87%AA%E5%B7%B1%E7%9A%84%E4%B8%8A%E6%B5%B7%E8%90%BD%E5%9C%B0%E7%AD%BE) — 769.8万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-11.md)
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
