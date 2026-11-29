# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-11-30 02:19**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [今年是暖冬前冬冷后冬暖](https://s.weibo.com/weibo?q=%23%E4%BB%8A%E5%B9%B4%E6%98%AF%E6%9A%96%E5%86%AC%E5%89%8D%E5%86%AC%E5%86%B7%E5%90%8E%E5%86%AC%E6%9A%96%23) — 21.8万
2. [青稚觉得白小纯不努力](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E8%A7%89%E5%BE%97%E7%99%BD%E5%B0%8F%E7%BA%AF%E4%B8%8D%E5%8A%AA%E5%8A%9B%23) — 16.6万
3. [服务消费上新解锁美好生活新体验](https://s.weibo.com/weibo?q=%23%E6%9C%8D%E5%8A%A1%E6%B6%88%E8%B4%B9%E4%B8%8A%E6%96%B0%E8%A7%A3%E9%94%81%E7%BE%8E%E5%A5%BD%E7%94%9F%E6%B4%BB%E6%96%B0%E4%BD%93%E9%AA%8C%23) — 15.5万
4. [厉娜和何洁谁在说谎](https://s.weibo.com/weibo?q=%E5%8E%89%E5%A8%9C%E5%92%8C%E4%BD%95%E6%B4%81%E8%B0%81%E5%9C%A8%E8%AF%B4%E8%B0%8E) — 15.3万 · 热
5. [曝沈佳润黄忆慈陆雨萱确定参加浪妹](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E6%B2%88%E4%BD%B3%E6%B6%A6%E9%BB%84%E5%BF%86%E6%85%88%E9%99%86%E9%9B%A8%E8%90%B1%E7%A1%AE%E5%AE%9A%E5%8F%82%E5%8A%A0%E6%B5%AA%E5%A6%B9%23) — 14.5万 · 热
6. [神23回地球](https://s.weibo.com/weibo?q=%23%E7%A5%9E23%E5%9B%9E%E5%9C%B0%E7%90%83%23) — 11.6万
7. [李在明登山鞋底开裂脱落画面](https://s.weibo.com/weibo?q=%23%E6%9D%8E%E5%9C%A8%E6%98%8E%E7%99%BB%E5%B1%B1%E9%9E%8B%E5%BA%95%E5%BC%80%E8%A3%82%E8%84%B1%E8%90%BD%E7%94%BB%E9%9D%A2%23) — 11万
8. [女子双腿绑21条活蛇过海关被拦](https://s.weibo.com/weibo?q=%23%E5%A5%B3%E5%AD%90%E5%8F%8C%E8%85%BF%E7%BB%9121%E6%9D%A1%E6%B4%BB%E8%9B%87%E8%BF%87%E6%B5%B7%E5%85%B3%E8%A2%AB%E6%8B%A6%23) — 11万
9. [深层龋齿怎么处理](https://s.weibo.com/weibo?q=%E6%B7%B1%E5%B1%82%E9%BE%8B%E9%BD%BF%E6%80%8E%E4%B9%88%E5%A4%84%E7%90%86) — 10.9万 · 新
10. [花2800万元建饮水工程却没水喝](https://s.weibo.com/weibo?q=%23%E8%8A%B12800%E4%B8%87%E5%85%83%E5%BB%BA%E9%A5%AE%E6%B0%B4%E5%B7%A5%E7%A8%8B%E5%8D%B4%E6%B2%A1%E6%B0%B4%E5%96%9D%23) — 10.9万
11. [王子璇评论区](https://s.weibo.com/weibo?q=%E7%8E%8B%E5%AD%90%E7%92%87%E8%AF%84%E8%AE%BA%E5%8C%BA) — 10.8万 · 热
12. [Lisa伴舞拍Lisa屁股](https://s.weibo.com/weibo?q=%23Lisa%E4%BC%B4%E8%88%9E%E6%8B%8DLisa%E5%B1%81%E8%82%A1%23) — 10.8万 · 热
13. [厉娜怕自己影响何洁掉粉](https://s.weibo.com/weibo?q=%23%E5%8E%89%E5%A8%9C%E6%80%95%E8%87%AA%E5%B7%B1%E5%BD%B1%E5%93%8D%E4%BD%95%E6%B4%81%E6%8E%89%E7%B2%89%23) — 10.7万 · 热
14. [于谦墓前摆满止咳片和手写信](https://s.weibo.com/weibo?q=%23%E4%BA%8E%E8%B0%A6%E5%A2%93%E5%89%8D%E6%91%86%E6%BB%A1%E6%AD%A2%E5%92%B3%E7%89%87%E5%92%8C%E6%89%8B%E5%86%99%E4%BF%A1%23) — 10.6万 · 热
15. [孙千完全千颂伊](https://s.weibo.com/weibo?q=%23%E5%AD%99%E5%8D%83%E5%AE%8C%E5%85%A8%E5%8D%83%E9%A2%82%E4%BC%8A%23) — 10.6万 · 剧集
16. [白敬亭 造梗](https://s.weibo.com/weibo?q=%E7%99%BD%E6%95%AC%E4%BA%AD+%E9%80%A0%E6%A2%97) — 10.6万 · 综艺
17. [你看见我的辛苦我就不辛苦](https://s.weibo.com/weibo?q=%E4%BD%A0%E7%9C%8B%E8%A7%81%E6%88%91%E7%9A%84%E8%BE%9B%E8%8B%A6%E6%88%91%E5%B0%B1%E4%B8%8D%E8%BE%9B%E8%8B%A6) — 9.8万
18. [央行26年来首次大修存贷款利率](https://s.weibo.com/weibo?q=%23%E5%A4%AE%E8%A1%8C26%E5%B9%B4%E6%9D%A5%E9%A6%96%E6%AC%A1%E5%A4%A7%E4%BF%AE%E5%AD%98%E8%B4%B7%E6%AC%BE%E5%88%A9%E7%8E%87%23) — 9.6万
19. [曝高迪抢大美手机删证据](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E9%AB%98%E8%BF%AA%E6%8A%A2%E5%A4%A7%E7%BE%8E%E6%89%8B%E6%9C%BA%E5%88%A0%E8%AF%81%E6%8D%AE%23) — 9.4万
20. [上海偶遇肖战](https://s.weibo.com/weibo?q=%23%E4%B8%8A%E6%B5%B7%E5%81%B6%E9%81%87%E8%82%96%E6%88%98%23) — 9.4万 · 新
21. [王子璇卷发教程翻车](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E5%AD%90%E7%92%87%E5%8D%B7%E5%8F%91%E6%95%99%E7%A8%8B%E7%BF%BB%E8%BD%A6%23) — 9.4万
22. [蔡徐坤清唱情人给许佳琪安崎伴奏](https://s.weibo.com/weibo?q=%23%E8%94%A1%E5%BE%90%E5%9D%A4%E6%B8%85%E5%94%B1%E6%83%85%E4%BA%BA%E7%BB%99%E8%AE%B8%E4%BD%B3%E7%90%AA%E5%AE%89%E5%B4%8E%E4%BC%B4%E5%A5%8F%23) — 9.4万 · 演出
23. [鲁豫被14岁女孩的表达惊艳到](https://s.weibo.com/weibo?q=%E9%B2%81%E8%B1%AB%E8%A2%AB14%E5%B2%81%E5%A5%B3%E5%AD%A9%E7%9A%84%E8%A1%A8%E8%BE%BE%E6%83%8A%E8%89%B3%E5%88%B0) — 9.3万
24. [曝大美助理聊天记录](https://s.weibo.com/weibo?q=%23%E6%9B%9D%E5%A4%A7%E7%BE%8E%E5%8A%A9%E7%90%86%E8%81%8A%E5%A4%A9%E8%AE%B0%E5%BD%95%23) — 9.1万
25. [白小纯夏决数据](https://s.weibo.com/weibo?q=%E7%99%BD%E5%B0%8F%E7%BA%AF%E5%A4%8F%E5%86%B3%E6%95%B0%E6%8D%AE) — 9.1万
26. [青稚平时成绩](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9A%E5%B9%B3%E6%97%B6%E6%88%90%E7%BB%A9%23) — 9万 · 新
27. [曾艳芬黄婷婷聊天记录](https://s.weibo.com/weibo?q=%E6%9B%BE%E8%89%B3%E8%8A%AC%E9%BB%84%E5%A9%B7%E5%A9%B7%E8%81%8A%E5%A4%A9%E8%AE%B0%E5%BD%95) — 8.5万
28. [半个娱乐圈歌手在看蔡徐坤演唱会](https://s.weibo.com/weibo?q=%23%E5%8D%8A%E4%B8%AA%E5%A8%B1%E4%B9%90%E5%9C%88%E6%AD%8C%E6%89%8B%E5%9C%A8%E7%9C%8B%E8%94%A1%E5%BE%90%E5%9D%A4%E6%BC%94%E5%94%B1%E4%BC%9A%23) — 8.1万 · 演出
29. [经常吃4种食物胃癌风险低](https://s.weibo.com/weibo?q=%23%E7%BB%8F%E5%B8%B8%E5%90%834%E7%A7%8D%E9%A3%9F%E7%89%A9%E8%83%83%E7%99%8C%E9%A3%8E%E9%99%A9%E4%BD%8E%23) — 8.1万
30. [中国男篮vs黎巴嫩男篮](https://s.weibo.com/weibo?q=%E4%B8%AD%E5%9B%BD%E7%94%B7%E7%AF%AEvs%E9%BB%8E%E5%B7%B4%E5%AB%A9%E7%94%B7%E7%AF%AE) — 8.1万 · 新
31. [3名航天员踏上回家之旅](https://s.weibo.com/weibo?q=%233%E5%90%8D%E8%88%AA%E5%A4%A9%E5%91%98%E8%B8%8F%E4%B8%8A%E5%9B%9E%E5%AE%B6%E4%B9%8B%E6%97%85%23) — 8.1万 · 新
32. [大叔谎称在跑车实际刷抖音](https://s.weibo.com/weibo?q=%E5%A4%A7%E5%8F%94%E8%B0%8E%E7%A7%B0%E5%9C%A8%E8%B7%91%E8%BD%A6%E5%AE%9E%E9%99%85%E5%88%B7%E6%8A%96%E9%9F%B3) — 8.1万 · 新
33. [许飞说别听我说看我做什么](https://s.weibo.com/weibo?q=%E8%AE%B8%E9%A3%9E%E8%AF%B4%E5%88%AB%E5%90%AC%E6%88%91%E8%AF%B4%E7%9C%8B%E6%88%91%E5%81%9A%E4%BB%80%E4%B9%88) — 8.1万
34. [时代峰峻回应左奇函相册](https://s.weibo.com/weibo?q=%23%E6%97%B6%E4%BB%A3%E5%B3%B0%E5%B3%BB%E5%9B%9E%E5%BA%94%E5%B7%A6%E5%A5%87%E5%87%BD%E7%9B%B8%E5%86%8C%23) — 6.6万
35. [香港餐厅说普通话遭甩脸](https://s.weibo.com/weibo?q=%E9%A6%99%E6%B8%AF%E9%A4%90%E5%8E%85%E8%AF%B4%E6%99%AE%E9%80%9A%E8%AF%9D%E9%81%AD%E7%94%A9%E8%84%B8) — 6.4万
36. [迪丽热巴扯披肩这一下](https://s.weibo.com/weibo?q=%23%E8%BF%AA%E4%B8%BD%E7%83%AD%E5%B7%B4%E6%89%AF%E6%8A%AB%E8%82%A9%E8%BF%99%E4%B8%80%E4%B8%8B%23) — 5.9万
37. [鹿晗gapday放的烟花是七彩祥云](https://s.weibo.com/weibo?q=%23%E9%B9%BF%E6%99%97gapday%E6%94%BE%E7%9A%84%E7%83%9F%E8%8A%B1%E6%98%AF%E4%B8%83%E5%BD%A9%E7%A5%A5%E4%BA%91%23) — 5.8万 · 新
38. [JackeyLove辟谣转会传闻](https://s.weibo.com/weibo?q=JackeyLove%E8%BE%9F%E8%B0%A3%E8%BD%AC%E4%BC%9A%E4%BC%A0%E9%97%BB) — 5.6万 · 新
39. [学生如厕四分钟后突然会写](https://s.weibo.com/weibo?q=%E5%AD%A6%E7%94%9F%E5%A6%82%E5%8E%95%E5%9B%9B%E5%88%86%E9%92%9F%E5%90%8E%E7%AA%81%E7%84%B6%E4%BC%9A%E5%86%99) — 5.3万
40. [范丞丞开跑车上班](https://s.weibo.com/weibo?q=%23%E8%8C%83%E4%B8%9E%E4%B8%9E%E5%BC%80%E8%B7%91%E8%BD%A6%E4%B8%8A%E7%8F%AD%23) — 5.3万
41. [宋亚轩鞋子上这是什么](https://s.weibo.com/weibo?q=%23%E5%AE%8B%E4%BA%9A%E8%BD%A9%E9%9E%8B%E5%AD%90%E4%B8%8A%E8%BF%99%E6%98%AF%E4%BB%80%E4%B9%88%23) — 5万
42. [许飞说付三万可以写序](https://s.weibo.com/weibo?q=%23%E8%AE%B8%E9%A3%9E%E8%AF%B4%E4%BB%98%E4%B8%89%E4%B8%87%E5%8F%AF%E4%BB%A5%E5%86%99%E5%BA%8F%23) — 5万
43. [被65岁婆婆的身材管理卷到了](https://s.weibo.com/weibo?q=%23%E8%A2%AB65%E5%B2%81%E5%A9%86%E5%A9%86%E7%9A%84%E8%BA%AB%E6%9D%90%E7%AE%A1%E7%90%86%E5%8D%B7%E5%88%B0%E4%BA%86%23) — 5万
44. [国考行测难度引考生吐槽](https://s.weibo.com/weibo?q=%E5%9B%BD%E8%80%83%E8%A1%8C%E6%B5%8B%E9%9A%BE%E5%BA%A6%E5%BC%95%E8%80%83%E7%94%9F%E5%90%90%E6%A7%BD) — 4.9万
45. [12306回应乘客静音车厢打牌](https://s.weibo.com/weibo?q=%2312306%E5%9B%9E%E5%BA%94%E4%B9%98%E5%AE%A2%E9%9D%99%E9%9F%B3%E8%BD%A6%E5%8E%A2%E6%89%93%E7%89%8C%23) — 4.6万
46. [王楚钦回应混双2比1印度组合](https://s.weibo.com/weibo?q=%23%E7%8E%8B%E6%A5%9A%E9%92%A6%E5%9B%9E%E5%BA%94%E6%B7%B7%E5%8F%8C2%E6%AF%941%E5%8D%B0%E5%BA%A6%E7%BB%84%E5%90%88%23) — 4.5万
47. [suk摘墨镜](https://s.weibo.com/weibo?q=%23suk%E6%91%98%E5%A2%A8%E9%95%9C%23) — 4.4万 · 新
48. [南京大屠杀幸存者首次缺席家祭](https://s.weibo.com/weibo?q=%23%E5%8D%97%E4%BA%AC%E5%A4%A7%E5%B1%A0%E6%9D%80%E5%B9%B8%E5%AD%98%E8%80%85%E9%A6%96%E6%AC%A1%E7%BC%BA%E5%B8%AD%E5%AE%B6%E7%A5%AD%23) — 4.3万
49. [两京十五日大结局](https://s.weibo.com/weibo?q=%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E5%A4%A7%E7%BB%93%E5%B1%80) — 4.3万 · 剧集
50. [SM艺人 心理问题](https://s.weibo.com/weibo?q=SM%E8%89%BA%E4%BA%BA+%E5%BF%83%E7%90%86%E9%97%AE%E9%A2%98) — 4.3万

### 抖音

1. [湘超半决赛湘潭绝杀娄底](https://www.douyin.com/search/%E6%B9%98%E8%B6%85%E5%8D%8A%E5%86%B3%E8%B5%9B%E6%B9%98%E6%BD%AD%E7%BB%9D%E6%9D%80%E5%A8%84%E5%BA%95) — 1209.2万
2. [东北人上了火车就开席](https://www.douyin.com/search/%E4%B8%9C%E5%8C%97%E4%BA%BA%E4%B8%8A%E4%BA%86%E7%81%AB%E8%BD%A6%E5%B0%B1%E5%BC%80%E5%B8%AD) — 1138.8万
3. [长征六号丙遥三运载火箭发射成功](https://www.douyin.com/search/%E9%95%BF%E5%BE%81%E5%85%AD%E5%8F%B7%E4%B8%99%E9%81%A5%E4%B8%89%E8%BF%90%E8%BD%BD%E7%81%AB%E7%AE%AD%E5%8F%91%E5%B0%84%E6%88%90%E5%8A%9F) — 1124.1万
4. [湘超长沙4:1永州晋级决赛](https://www.douyin.com/search/%E6%B9%98%E8%B6%85%E9%95%BF%E6%B2%994:1%E6%B0%B8%E5%B7%9E%E6%99%8B%E7%BA%A7%E5%86%B3%E8%B5%9B) — 1097.3万
5. [阿图什杯阿克苏益民队夺冠](https://www.douyin.com/search/%E9%98%BF%E5%9B%BE%E4%BB%80%E6%9D%AF%E9%98%BF%E5%85%8B%E8%8B%8F%E7%9B%8A%E6%B0%91%E9%98%9F%E5%A4%BA%E5%86%A0) — 1028.4万
6. [直20F首次公开亮相](https://www.douyin.com/search/%E7%9B%B420F%E9%A6%96%E6%AC%A1%E5%85%AC%E5%BC%80%E4%BA%AE%E7%9B%B8) — 1026.3万
7. [英超埃弗顿1:1利物浦](https://www.douyin.com/search/%E8%8B%B1%E8%B6%85%E5%9F%83%E5%BC%97%E9%A1%BF1:1%E5%88%A9%E7%89%A9%E6%B5%A6) — 918.2万
8. [神舟二十三号返回在即救护队备勤](https://www.douyin.com/search/%E7%A5%9E%E8%88%9F%E4%BA%8C%E5%8D%81%E4%B8%89%E5%8F%B7%E8%BF%94%E5%9B%9E%E5%9C%A8%E5%8D%B3%E6%95%91%E6%8A%A4%E9%98%9F%E5%A4%87%E5%8B%A4) — 918.2万
9. [王楚钦孙颖莎2:1胜印度组合](https://www.douyin.com/search/%E7%8E%8B%E6%A5%9A%E9%92%A6%E5%AD%99%E9%A2%96%E8%8E%8E2:1%E8%83%9C%E5%8D%B0%E5%BA%A6%E7%BB%84%E5%90%88) — 915.5万
10. [和伍六七一起守护小鸡岛](https://www.douyin.com/search/%E5%92%8C%E4%BC%8D%E5%85%AD%E4%B8%83%E4%B8%80%E8%B5%B7%E5%AE%88%E6%8A%A4%E5%B0%8F%E9%B8%A1%E5%B2%9B) — 914万
11. [比玩捏捏更过瘾的是自己做捏捏](https://www.douyin.com/search/%E6%AF%94%E7%8E%A9%E6%8D%8F%E6%8D%8F%E6%9B%B4%E8%BF%87%E7%98%BE%E7%9A%84%E6%98%AF%E8%87%AA%E5%B7%B1%E5%81%9A%E6%8D%8F%E6%8D%8F) — 913.3万
12. [第五人格新角色技能公开](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E6%96%B0%E8%A7%92%E8%89%B2%E6%8A%80%E8%83%BD%E5%85%AC%E5%BC%80) — 899.3万
13. [“氨糖”是治关节炎“神药”吗](https://www.douyin.com/search/%E2%80%9C%E6%B0%A8%E7%B3%96%E2%80%9D%E6%98%AF%E6%B2%BB%E5%85%B3%E8%8A%82%E7%82%8E%E2%80%9C%E7%A5%9E%E8%8D%AF%E2%80%9D%E5%90%97) — 883.5万
14. [王子异现身蔡徐坤香港演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%AD%90%E5%BC%82%E7%8E%B0%E8%BA%AB%E8%94%A1%E5%BE%90%E5%9D%A4%E9%A6%99%E6%B8%AF%E6%BC%94%E5%94%B1%E4%BC%9A) — 880万
15. [感受都市御姐风穿搭](https://www.douyin.com/search/%E6%84%9F%E5%8F%97%E9%83%BD%E5%B8%82%E5%BE%A1%E5%A7%90%E9%A3%8E%E7%A9%BF%E6%90%AD) — 875万
16. [天赐杯表演赛太有活了](https://www.douyin.com/search/%E5%A4%A9%E8%B5%90%E6%9D%AF%E8%A1%A8%E6%BC%94%E8%B5%9B%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) — 858.6万
17. [男篮世预赛对阵黎巴嫩名单出炉](https://www.douyin.com/search/%E7%94%B7%E7%AF%AE%E4%B8%96%E9%A2%84%E8%B5%9B%E5%AF%B9%E9%98%B5%E9%BB%8E%E5%B7%B4%E5%AB%A9%E5%90%8D%E5%8D%95%E5%87%BA%E7%82%89) — 856.4万
18. [杨瀚森确诊左脚踝高位扭伤](https://www.douyin.com/search/%E6%9D%A8%E7%80%9A%E6%A3%AE%E7%A1%AE%E8%AF%8A%E5%B7%A6%E8%84%9A%E8%B8%9D%E9%AB%98%E4%BD%8D%E6%89%AD%E4%BC%A4) — 835.1万
19. [广东连无人机表演都是烧鹅](https://www.douyin.com/search/%E5%B9%BF%E4%B8%9C%E8%BF%9E%E6%97%A0%E4%BA%BA%E6%9C%BA%E8%A1%A8%E6%BC%94%E9%83%BD%E6%98%AF%E7%83%A7%E9%B9%85) — 784.7万
20. [上天安排的最大嘛](https://www.douyin.com/search/%E4%B8%8A%E5%A4%A9%E5%AE%89%E6%8E%92%E7%9A%84%E6%9C%80%E5%A4%A7%E5%98%9B) — 783.4万
21. [两京十五日热度破万](https://www.douyin.com/search/%E4%B8%A4%E4%BA%AC%E5%8D%81%E4%BA%94%E6%97%A5%E7%83%AD%E5%BA%A6%E7%A0%B4%E4%B8%87) — 780.7万
22. [大吉大利S9总冠军321战队](https://www.douyin.com/search/%E5%A4%A7%E5%90%89%E5%A4%A7%E5%88%A9S9%E6%80%BB%E5%86%A0%E5%86%9B321%E6%88%98%E9%98%9F) — 779.7万
23. [出发团各家工作室都在卷神图](https://www.douyin.com/search/%E5%87%BA%E5%8F%91%E5%9B%A2%E5%90%84%E5%AE%B6%E5%B7%A5%E4%BD%9C%E5%AE%A4%E9%83%BD%E5%9C%A8%E5%8D%B7%E7%A5%9E%E5%9B%BE) — 778.3万
24. [2027国考行测考生反馈图推难](https://www.douyin.com/search/2027%E5%9B%BD%E8%80%83%E8%A1%8C%E6%B5%8B%E8%80%83%E7%94%9F%E5%8F%8D%E9%A6%88%E5%9B%BE%E6%8E%A8%E9%9A%BE) — 778.3万
25. [迷核舞高燃版](https://www.douyin.com/search/%E8%BF%B7%E6%A0%B8%E8%88%9E%E9%AB%98%E7%87%83%E7%89%88) — 777.3万
26. [LVG第二阶段两连败](https://www.douyin.com/search/LVG%E7%AC%AC%E4%BA%8C%E9%98%B6%E6%AE%B5%E4%B8%A4%E8%BF%9E%E8%B4%A5) — 777.1万
27. [Baby Baby你知道吗](https://www.douyin.com/search/Baby%20Baby%E4%BD%A0%E7%9F%A5%E9%81%93%E5%90%97) — 775.4万
28. [与黄景瑜抗衡的是贾冰的冷面教程](https://www.douyin.com/search/%E4%B8%8E%E9%BB%84%E6%99%AF%E7%91%9C%E6%8A%97%E8%A1%A1%E7%9A%84%E6%98%AF%E8%B4%BE%E5%86%B0%E7%9A%84%E5%86%B7%E9%9D%A2%E6%95%99%E7%A8%8B) — 774.2万
29. [王嘉尔重庆演唱会](https://www.douyin.com/search/%E7%8E%8B%E5%98%89%E5%B0%94%E9%87%8D%E5%BA%86%E6%BC%94%E5%94%B1%E4%BC%9A) — 774.1万
30. [无声的回响大结局](https://www.douyin.com/search/%E6%97%A0%E5%A3%B0%E7%9A%84%E5%9B%9E%E5%93%8D%E5%A4%A7%E7%BB%93%E5%B1%80) — 773.4万
31. [连风都在帮白鹿出片](https://www.douyin.com/search/%E8%BF%9E%E9%A3%8E%E9%83%BD%E5%9C%A8%E5%B8%AE%E7%99%BD%E9%B9%BF%E5%87%BA%E7%89%87) — 773.2万
32. [长春海洋馆小企鹅在线征名](https://www.douyin.com/search/%E9%95%BF%E6%98%A5%E6%B5%B7%E6%B4%8B%E9%A6%86%E5%B0%8F%E4%BC%81%E9%B9%85%E5%9C%A8%E7%BA%BF%E5%BE%81%E5%90%8D) — 772.9万
33. [贾冰冷面复刻](https://www.douyin.com/search/%E8%B4%BE%E5%86%B0%E5%86%B7%E9%9D%A2%E5%A4%8D%E5%88%BB) — 772万
34. [覆面系双人穿搭申请出战](https://www.douyin.com/search/%E8%A6%86%E9%9D%A2%E7%B3%BB%E5%8F%8C%E4%BA%BA%E7%A9%BF%E6%90%AD%E7%94%B3%E8%AF%B7%E5%87%BA%E6%88%98) — 771.8万
35. [谁的宿舍还没两只鸵鸟了](https://www.douyin.com/search/%E8%B0%81%E7%9A%84%E5%AE%BF%E8%88%8D%E8%BF%98%E6%B2%A1%E4%B8%A4%E5%8F%AA%E9%B8%B5%E9%B8%9F%E4%BA%86) — 771.1万
36. [易烊千玺把生日单曲mv拍成了喜剧](https://www.douyin.com/search/%E6%98%93%E7%83%8A%E5%8D%83%E7%8E%BA%E6%8A%8A%E7%94%9F%E6%97%A5%E5%8D%95%E6%9B%B2mv%E6%8B%8D%E6%88%90%E4%BA%86%E5%96%9C%E5%89%A7) — 770.8万
37. [边伯贤澳门见面会唱了女孩](https://www.douyin.com/search/%E8%BE%B9%E4%BC%AF%E8%B4%A4%E6%BE%B3%E9%97%A8%E8%A7%81%E9%9D%A2%E4%BC%9A%E5%94%B1%E4%BA%86%E5%A5%B3%E5%AD%A9) — 769.5万
38. [懂事的朋友已备好超长长长红包](https://www.douyin.com/search/%E6%87%82%E4%BA%8B%E7%9A%84%E6%9C%8B%E5%8F%8B%E5%B7%B2%E5%A4%87%E5%A5%BD%E8%B6%85%E9%95%BF%E9%95%BF%E9%95%BF%E7%BA%A2%E5%8C%85) — 769.1万
39. [三角洲应援限定动作领取攻略](https://www.douyin.com/search/%E4%B8%89%E8%A7%92%E6%B4%B2%E5%BA%94%E6%8F%B4%E9%99%90%E5%AE%9A%E5%8A%A8%E4%BD%9C%E9%A2%86%E5%8F%96%E6%94%BB%E7%95%A5) — 769.1万
40. [韩振 我家门口开了一朵茉莉](https://www.douyin.com/search/%E9%9F%A9%E6%8C%AF%20%E6%88%91%E5%AE%B6%E9%97%A8%E5%8F%A3%E5%BC%80%E4%BA%86%E4%B8%80%E6%9C%B5%E8%8C%89%E8%8E%89) — 768.6万
41. [寰际杭州双职业赛](https://www.douyin.com/search/%E5%AF%B0%E9%99%85%E6%9D%AD%E5%B7%9E%E5%8F%8C%E8%81%8C%E4%B8%9A%E8%B5%9B) — 768万
42. [谁不想接姜月初飞升事业运](https://www.douyin.com/search/%E8%B0%81%E4%B8%8D%E6%83%B3%E6%8E%A5%E5%A7%9C%E6%9C%88%E5%88%9D%E9%A3%9E%E5%8D%87%E4%BA%8B%E4%B8%9A%E8%BF%90) — 767.3万
43. [沉浸式吃巧克力](https://www.douyin.com/search/%E6%B2%89%E6%B5%B8%E5%BC%8F%E5%90%83%E5%B7%A7%E5%85%8B%E5%8A%9B) — 767.3万
44. [跟着恩利逛吃沈阳找回童年记忆](https://www.douyin.com/search/%E8%B7%9F%E7%9D%80%E6%81%A9%E5%88%A9%E9%80%9B%E5%90%83%E6%B2%88%E9%98%B3%E6%89%BE%E5%9B%9E%E7%AB%A5%E5%B9%B4%E8%AE%B0%E5%BF%86) — 766.9万
45. [我就这样暴力长开](https://www.douyin.com/search/%E6%88%91%E5%B0%B1%E8%BF%99%E6%A0%B7%E6%9A%B4%E5%8A%9B%E9%95%BF%E5%BC%80) — 766.7万
46. [种粮农民为啥感谢李少昆](https://www.douyin.com/search/%E7%A7%8D%E7%B2%AE%E5%86%9C%E6%B0%91%E4%B8%BA%E5%95%A5%E6%84%9F%E8%B0%A2%E6%9D%8E%E5%B0%91%E6%98%86) — 766.1万
47. [穿成蓝色妖姬去见蔡徐坤](https://www.douyin.com/search/%E7%A9%BF%E6%88%90%E8%93%9D%E8%89%B2%E5%A6%96%E5%A7%AC%E5%8E%BB%E8%A7%81%E8%94%A1%E5%BE%90%E5%9D%A4) — 765.8万
48. [请接收陈奕恒陈浚铭的表白](https://www.douyin.com/search/%E8%AF%B7%E6%8E%A5%E6%94%B6%E9%99%88%E5%A5%95%E6%81%92%E9%99%88%E6%B5%9A%E9%93%AD%E7%9A%84%E8%A1%A8%E7%99%BD) — 765.5万
49. [熊出没之探险日记开播9周年](https://www.douyin.com/search/%E7%86%8A%E5%87%BA%E6%B2%A1%E4%B9%8B%E6%8E%A2%E9%99%A9%E6%97%A5%E8%AE%B0%E5%BC%80%E6%92%AD9%E5%91%A8%E5%B9%B4) — 765.5万
50. [谭松韵又学会了一支手势舞](https://www.douyin.com/search/%E8%B0%AD%E6%9D%BE%E9%9F%B5%E5%8F%88%E5%AD%A6%E4%BC%9A%E4%BA%86%E4%B8%80%E6%94%AF%E6%89%8B%E5%8A%BF%E8%88%9E) — 765.3万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-11-30.md)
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
