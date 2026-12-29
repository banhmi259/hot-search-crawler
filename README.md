# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> 数据更新于 **2026-12-30 05:35**（Asia/Shanghai），展示今日榜单前 50。

### 微博

1. [长白头发可能是身体在保护你](https://s.weibo.com/weibo?q=%23%E9%95%BF%E7%99%BD%E5%A4%B4%E5%8F%91%E5%8F%AF%E8%83%BD%E6%98%AF%E8%BA%AB%E4%BD%93%E5%9C%A8%E4%BF%9D%E6%8A%A4%E4%BD%A0%23) — 17.1万
2. [内娱拍不出的上位感AI短剧给了](https://s.weibo.com/weibo?q=%23%E5%86%85%E5%A8%B1%E6%8B%8D%E4%B8%8D%E5%87%BA%E7%9A%84%E4%B8%8A%E4%BD%8D%E6%84%9FAI%E7%9F%AD%E5%89%A7%E7%BB%99%E4%BA%86%23) — 12.5万 · 热
3. [一组数据感知中国经济发展活力](https://s.weibo.com/weibo?q=%23%E4%B8%80%E7%BB%84%E6%95%B0%E6%8D%AE%E6%84%9F%E7%9F%A5%E4%B8%AD%E5%9B%BD%E7%BB%8F%E6%B5%8E%E5%8F%91%E5%B1%95%E6%B4%BB%E5%8A%9B%23) — 9.8万
4. [谭秦东曾说当年是被校友举报](https://s.weibo.com/weibo?q=%23%E8%B0%AD%E7%A7%A6%E4%B8%9C%E6%9B%BE%E8%AF%B4%E5%BD%93%E5%B9%B4%E6%98%AF%E8%A2%AB%E6%A0%A1%E5%8F%8B%E4%B8%BE%E6%8A%A5%23) — 5.8万
5. [王天辰郭晓婷吻戏激烈](https://s.weibo.com/weibo?q=%E7%8E%8B%E5%A4%A9%E8%BE%B0%E9%83%AD%E6%99%93%E5%A9%B7%E5%90%BB%E6%88%8F%E6%BF%80%E7%83%88) — 4.9万 · 剧集
6. [杨超越一直聊八卦被限流](https://s.weibo.com/weibo?q=%23%E6%9D%A8%E8%B6%85%E8%B6%8A%E4%B8%80%E7%9B%B4%E8%81%8A%E5%85%AB%E5%8D%A6%E8%A2%AB%E9%99%90%E6%B5%81%23) — 4.9万 · 热
7. [金晨路人缘](https://s.weibo.com/weibo?q=%E9%87%91%E6%99%A8%E8%B7%AF%E4%BA%BA%E7%BC%98) — 4.8万 · 热
8. [谭秦东去世妻子发讣告](https://s.weibo.com/weibo?q=%E8%B0%AD%E7%A7%A6%E4%B8%9C%E5%8E%BB%E4%B8%96%E5%A6%BB%E5%AD%90%E5%8F%91%E8%AE%A3%E5%91%8A) — 4.2万
9. [古巴问题或成中俄美关系新变量](https://s.weibo.com/weibo?q=%23%E5%8F%A4%E5%B7%B4%E9%97%AE%E9%A2%98%E6%88%96%E6%88%90%E4%B8%AD%E4%BF%84%E7%BE%8E%E5%85%B3%E7%B3%BB%E6%96%B0%E5%8F%98%E9%87%8F%23) — 4.2万
10. [谭秦东曾说1天需吃8种药](https://s.weibo.com/weibo?q=%23%E8%B0%AD%E7%A7%A6%E4%B8%9C%E6%9B%BE%E8%AF%B41%E5%A4%A9%E9%9C%80%E5%90%838%E7%A7%8D%E8%8D%AF%23) — 4.2万
11. [国补](https://s.weibo.com/weibo?q=%E5%9B%BD%E8%A1%A5) — 4.2万 · 热
12. [嗯哼男版霍思燕](https://s.weibo.com/weibo?q=%23%E5%97%AF%E5%93%BC%E7%94%B7%E7%89%88%E9%9C%8D%E6%80%9D%E7%87%95%23) — 4.1万 · 热
13. [鸿茅药酒事件后谭秦东接受精神治疗](https://s.weibo.com/weibo?q=%23%E9%B8%BF%E8%8C%85%E8%8D%AF%E9%85%92%E4%BA%8B%E4%BB%B6%E5%90%8E%E8%B0%AD%E7%A7%A6%E4%B8%9C%E6%8E%A5%E5%8F%97%E7%B2%BE%E7%A5%9E%E6%B2%BB%E7%96%97%23) — 4.1万
14. [谭秦东被羁押97天](https://s.weibo.com/weibo?q=%E8%B0%AD%E7%A7%A6%E4%B8%9C%E8%A2%AB%E7%BE%81%E6%8A%BC97%E5%A4%A9) — 4.1万
15. [2027燃油车退出国补](https://s.weibo.com/weibo?q=2027%E7%87%83%E6%B2%B9%E8%BD%A6%E9%80%80%E5%87%BA%E5%9B%BD%E8%A1%A5) — 4.1万
16. [朴灿烈澄清](https://s.weibo.com/weibo?q=%E6%9C%B4%E7%81%BF%E7%83%88%E6%BE%84%E6%B8%85) — 4.1万
17. [喜羊羊为何没成春晚吉祥物](https://s.weibo.com/weibo?q=%23%E5%96%9C%E7%BE%8A%E7%BE%8A%E4%B8%BA%E4%BD%95%E6%B2%A1%E6%88%90%E6%98%A5%E6%99%9A%E5%90%89%E7%A5%A5%E7%89%A9%23) — 4.1万 · 晚会
18. [于正吐槽后会友期不真实](https://s.weibo.com/weibo?q=%23%E4%BA%8E%E6%AD%A3%E5%90%90%E6%A7%BD%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E4%B8%8D%E7%9C%9F%E5%AE%9E%23) — 4.1万
19. [周杰伦单曲摇滚圣徒上线](https://s.weibo.com/weibo?q=%23%E5%91%A8%E6%9D%B0%E4%BC%A6%E5%8D%95%E6%9B%B2%E6%91%87%E6%BB%9A%E5%9C%A3%E5%BE%92%E4%B8%8A%E7%BA%BF%23) — 4.1万 · 音乐
20. [刘浩存黄轩就是教科书版的大大方方](https://s.weibo.com/weibo?q=%23%E5%88%98%E6%B5%A9%E5%AD%98%E9%BB%84%E8%BD%A9%E5%B0%B1%E6%98%AF%E6%95%99%E7%A7%91%E4%B9%A6%E7%89%88%E7%9A%84%E5%A4%A7%E5%A4%A7%E6%96%B9%E6%96%B9%23) — 4万 · 剧集
21. [41万卖儿子画有人问还在吗](https://s.weibo.com/weibo?q=41%E4%B8%87%E5%8D%96%E5%84%BF%E5%AD%90%E7%94%BB%E6%9C%89%E4%BA%BA%E9%97%AE%E8%BF%98%E5%9C%A8%E5%90%97) — 4万
22. [2027年手机国补正式退出](https://s.weibo.com/weibo?q=%232027%E5%B9%B4%E6%89%8B%E6%9C%BA%E5%9B%BD%E8%A1%A5%E6%AD%A3%E5%BC%8F%E9%80%80%E5%87%BA%23) — 4万
23. [鸿茅官方店铺恢复商品链接](https://s.weibo.com/weibo?q=%23%E9%B8%BF%E8%8C%85%E5%AE%98%E6%96%B9%E5%BA%97%E9%93%BA%E6%81%A2%E5%A4%8D%E5%95%86%E5%93%81%E9%93%BE%E6%8E%A5%23) — 3.9万
24. [张萌回应后会友期有剧本吗](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E8%90%8C%E5%9B%9E%E5%BA%94%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E6%9C%89%E5%89%A7%E6%9C%AC%E5%90%97%23) — 3.7万 · 综艺
25. [感觉赵又廷好想牵高圆圆的手](https://s.weibo.com/weibo?q=%23%E6%84%9F%E8%A7%89%E8%B5%B5%E5%8F%88%E5%BB%B7%E5%A5%BD%E6%83%B3%E7%89%B5%E9%AB%98%E5%9C%86%E5%9C%86%E7%9A%84%E6%89%8B%23) — 3.6万
26. [天霸](https://s.weibo.com/weibo?q=%E5%A4%A9%E9%9C%B8) — 3.2万
27. [谭秦东本月初仍在讨论槟榔危害](https://s.weibo.com/weibo?q=%23%E8%B0%AD%E7%A7%A6%E4%B8%9C%E6%9C%AC%E6%9C%88%E5%88%9D%E4%BB%8D%E5%9C%A8%E8%AE%A8%E8%AE%BA%E6%A7%9F%E6%A6%94%E5%8D%B1%E5%AE%B3%23) — 3.2万
28. [优化消费品以旧换新实施方式](https://s.weibo.com/weibo?q=%23%E4%BC%98%E5%8C%96%E6%B6%88%E8%B4%B9%E5%93%81%E4%BB%A5%E6%97%A7%E6%8D%A2%E6%96%B0%E5%AE%9E%E6%96%BD%E6%96%B9%E5%BC%8F%23) — 3.2万
29. [AI越来越聪明我们咋越来越忙](https://s.weibo.com/weibo?q=%23AI%E8%B6%8A%E6%9D%A5%E8%B6%8A%E8%81%AA%E6%98%8E%E6%88%91%E4%BB%AC%E5%92%8B%E8%B6%8A%E6%9D%A5%E8%B6%8A%E5%BF%99%23) — 3.2万
30. [2026中国体育十大新闻](https://s.weibo.com/weibo?q=%232026%E4%B8%AD%E5%9B%BD%E4%BD%93%E8%82%B2%E5%8D%81%E5%A4%A7%E6%96%B0%E9%97%BB%23) — 3.2万
31. [谭秦东曾说鸿茅药酒事件是被老天选中](https://s.weibo.com/weibo?q=%23%E8%B0%AD%E7%A7%A6%E4%B8%9C%E6%9B%BE%E8%AF%B4%E9%B8%BF%E8%8C%85%E8%8D%AF%E9%85%92%E4%BA%8B%E4%BB%B6%E6%98%AF%E8%A2%AB%E8%80%81%E5%A4%A9%E9%80%89%E4%B8%AD%23) — 3.2万
32. [朴灿烈 赵贤善](https://s.weibo.com/weibo?q=%E6%9C%B4%E7%81%BF%E7%83%88+%E8%B5%B5%E8%B4%A4%E5%96%84) — 3.2万
33. [养猫后发现自己像讨厌的家长](https://s.weibo.com/weibo?q=%E5%85%BB%E7%8C%AB%E5%90%8E%E5%8F%91%E7%8E%B0%E8%87%AA%E5%B7%B1%E5%83%8F%E8%AE%A8%E5%8E%8C%E7%9A%84%E5%AE%B6%E9%95%BF) — 3.2万
34. [中老年人是鸿茅药酒日常主力购买人群](https://s.weibo.com/weibo?q=%23%E4%B8%AD%E8%80%81%E5%B9%B4%E4%BA%BA%E6%98%AF%E9%B8%BF%E8%8C%85%E8%8D%AF%E9%85%92%E6%97%A5%E5%B8%B8%E4%B8%BB%E5%8A%9B%E8%B4%AD%E4%B9%B0%E4%BA%BA%E7%BE%A4%23) — 3.2万 · 新
35. [爷爷被爷爷的爷爷教育了](https://s.weibo.com/weibo?q=%E7%88%B7%E7%88%B7%E8%A2%AB%E7%88%B7%E7%88%B7%E7%9A%84%E7%88%B7%E7%88%B7%E6%95%99%E8%82%B2%E4%BA%86) — 2.9万
36. [青稚PEL运动会旋转桶游戏](https://s.weibo.com/weibo?q=%23%E9%9D%92%E7%A8%9APEL%E8%BF%90%E5%8A%A8%E4%BC%9A%E6%97%8B%E8%BD%AC%E6%A1%B6%E6%B8%B8%E6%88%8F%23) — 2.8万
37. [花稚](https://s.weibo.com/weibo?q=%E8%8A%B1%E7%A8%9A) — 2.8万
38. [两对夫妻拼车自驾318到波密散伙](https://s.weibo.com/weibo?q=%E4%B8%A4%E5%AF%B9%E5%A4%AB%E5%A6%BB%E6%8B%BC%E8%BD%A6%E8%87%AA%E9%A9%BE318%E5%88%B0%E6%B3%A2%E5%AF%86%E6%95%A3%E4%BC%99) — 2.8万
39. [周深四个月把橘猫养成橘猪](https://s.weibo.com/weibo?q=%23%E5%91%A8%E6%B7%B1%E5%9B%9B%E4%B8%AA%E6%9C%88%E6%8A%8A%E6%A9%98%E7%8C%AB%E5%85%BB%E6%88%90%E6%A9%98%E7%8C%AA%23) — 2.8万
40. [AI黑客打穿50多家银企通道](https://s.weibo.com/weibo?q=AI%E9%BB%91%E5%AE%A2%E6%89%93%E7%A9%BF50%E5%A4%9A%E5%AE%B6%E9%93%B6%E4%BC%81%E9%80%9A%E9%81%93) — 2.8万
41. [白小纯青稚九尾TOP3](https://s.weibo.com/weibo?q=%23%E7%99%BD%E5%B0%8F%E7%BA%AF%E9%9D%92%E7%A8%9A%E4%B9%9D%E5%B0%BETOP3%23) — 2.8万
42. [谭秦东曾说总要有人说几句实话](https://s.weibo.com/weibo?q=%E8%B0%AD%E7%A7%A6%E4%B8%9C%E6%9B%BE%E8%AF%B4%E6%80%BB%E8%A6%81%E6%9C%89%E4%BA%BA%E8%AF%B4%E5%87%A0%E5%8F%A5%E5%AE%9E%E8%AF%9D) — 2.8万 · 新
43. [管泽元发文告别游戏风云](https://s.weibo.com/weibo?q=%23%E7%AE%A1%E6%B3%BD%E5%85%83%E5%8F%91%E6%96%87%E5%91%8A%E5%88%AB%E6%B8%B8%E6%88%8F%E9%A3%8E%E4%BA%91%23) — 2.8万
44. [张维伊赚点钱都给董璇花了](https://s.weibo.com/weibo?q=%23%E5%BC%A0%E7%BB%B4%E4%BC%8A%E8%B5%9A%E7%82%B9%E9%92%B1%E9%83%BD%E7%BB%99%E8%91%A3%E7%92%87%E8%8A%B1%E4%BA%86%23) — 2.8万
45. [AI黑客偷钱损失谁承担](https://s.weibo.com/weibo?q=AI%E9%BB%91%E5%AE%A2%E5%81%B7%E9%92%B1%E6%8D%9F%E5%A4%B1%E8%B0%81%E6%89%BF%E6%8B%85) — 2.8万
46. [2027国补汽车补贴细则](https://s.weibo.com/weibo?q=2027%E5%9B%BD%E8%A1%A5%E6%B1%BD%E8%BD%A6%E8%A1%A5%E8%B4%B4%E7%BB%86%E5%88%99) — 2.8万
47. [肖战直播狂飙东北话](https://s.weibo.com/weibo?q=%23%E8%82%96%E6%88%98%E7%9B%B4%E6%92%AD%E7%8B%82%E9%A3%99%E4%B8%9C%E5%8C%97%E8%AF%9D%23) — 2.8万 · 新
48. [央企增持股票稳市](https://s.weibo.com/weibo?q=%E5%A4%AE%E4%BC%81%E5%A2%9E%E6%8C%81%E8%82%A1%E7%A5%A8%E7%A8%B3%E5%B8%82) — 2.8万
49. [文王回应整容](https://s.weibo.com/weibo?q=%23%E6%96%87%E7%8E%8B%E5%9B%9E%E5%BA%94%E6%95%B4%E5%AE%B9%23) — 2.8万
50. [王楚钦感谢大家一年又一年的陪伴](https://s.weibo.com/weibo?q=%E7%8E%8B%E6%A5%9A%E9%92%A6%E6%84%9F%E8%B0%A2%E5%A4%A7%E5%AE%B6%E4%B8%80%E5%B9%B4%E5%8F%88%E4%B8%80%E5%B9%B4%E7%9A%84%E9%99%AA%E4%BC%B4) — 2.8万

### 抖音

1. [副部级“老虎”倪强被判死缓](https://www.douyin.com/search/%E5%89%AF%E9%83%A8%E7%BA%A7%E2%80%9C%E8%80%81%E8%99%8E%E2%80%9D%E5%80%AA%E5%BC%BA%E8%A2%AB%E5%88%A4%E6%AD%BB%E7%BC%93) — 1162.9万
2. [普京确认俄导弹误入芬兰](https://www.douyin.com/search/%E6%99%AE%E4%BA%AC%E7%A1%AE%E8%AE%A4%E4%BF%84%E5%AF%BC%E5%BC%B9%E8%AF%AF%E5%85%A5%E8%8A%AC%E5%85%B0) — 1140.2万
3. [节前消费市场热起来了](https://www.douyin.com/search/%E8%8A%82%E5%89%8D%E6%B6%88%E8%B4%B9%E5%B8%82%E5%9C%BA%E7%83%AD%E8%B5%B7%E6%9D%A5%E4%BA%86) — 1134.3万
4. [小蛋糕才是糕手跨年硬通货](https://www.douyin.com/search/%E5%B0%8F%E8%9B%8B%E7%B3%95%E6%89%8D%E6%98%AF%E7%B3%95%E6%89%8B%E8%B7%A8%E5%B9%B4%E7%A1%AC%E9%80%9A%E8%B4%A7) — 1133.4万
5. [2026不扫兴2027更尽兴](https://www.douyin.com/search/2026%E4%B8%8D%E6%89%AB%E5%85%B42027%E6%9B%B4%E5%B0%BD%E5%85%B4) — 1075.9万
6. [年末将至请健康请幸福请顺利](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E5%B0%86%E8%87%B3%E8%AF%B7%E5%81%A5%E5%BA%B7%E8%AF%B7%E5%B9%B8%E7%A6%8F%E8%AF%B7%E9%A1%BA%E5%88%A9) — 1054.5万
7. [AI诗人演唱会你听过吗](https://www.douyin.com/search/AI%E8%AF%97%E4%BA%BA%E6%BC%94%E5%94%B1%E4%BC%9A%E4%BD%A0%E5%90%AC%E8%BF%87%E5%90%97) — 943.4万
8. [运动员年度总结时间到](https://www.douyin.com/search/%E8%BF%90%E5%8A%A8%E5%91%98%E5%B9%B4%E5%BA%A6%E6%80%BB%E7%BB%93%E6%97%B6%E9%97%B4%E5%88%B0) — 942.9万
9. [人类是由大辣椒进化而来的](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E6%98%AF%E7%94%B1%E5%A4%A7%E8%BE%A3%E6%A4%92%E8%BF%9B%E5%8C%96%E8%80%8C%E6%9D%A5%E7%9A%84) — 938.8万
10. [和马思纯一起friendtrip](https://www.douyin.com/search/%E5%92%8C%E9%A9%AC%E6%80%9D%E7%BA%AF%E4%B8%80%E8%B5%B7friendtrip) — 935.4万
11. [火影创作者年会太有活了](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E5%88%9B%E4%BD%9C%E8%80%85%E5%B9%B4%E4%BC%9A%E5%A4%AA%E6%9C%89%E6%B4%BB%E4%BA%86) — 934.4万
12. [长生永远在为美顺准备惊喜](https://www.douyin.com/search/%E9%95%BF%E7%94%9F%E6%B0%B8%E8%BF%9C%E5%9C%A8%E4%B8%BA%E7%BE%8E%E9%A1%BA%E5%87%86%E5%A4%87%E6%83%8A%E5%96%9C) — 926.8万
13. [看美顺与长生流幸福的泪](https://www.douyin.com/search/%E7%9C%8B%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E6%B5%81%E5%B9%B8%E7%A6%8F%E7%9A%84%E6%B3%AA) — 897.9万
14. [2027春晚分会场官宣](https://www.douyin.com/search/2027%E6%98%A5%E6%99%9A%E5%88%86%E4%BC%9A%E5%9C%BA%E5%AE%98%E5%AE%A3) — 896.8万
15. [C罗呼吁各国领袖停止战争](https://www.douyin.com/search/C%E7%BD%97%E5%91%BC%E5%90%81%E5%90%84%E5%9B%BD%E9%A2%86%E8%A2%96%E5%81%9C%E6%AD%A2%E6%88%98%E4%BA%89) — 878.7万
16. [做我的猫转场挑战](https://www.douyin.com/search/%E5%81%9A%E6%88%91%E7%9A%84%E7%8C%AB%E8%BD%AC%E5%9C%BA%E6%8C%91%E6%88%98) — 796.5万
17. [下周的事我们明年再聊](https://www.douyin.com/search/%E4%B8%8B%E5%91%A8%E7%9A%84%E4%BA%8B%E6%88%91%E4%BB%AC%E6%98%8E%E5%B9%B4%E5%86%8D%E8%81%8A) — 781.9万
18. [一口气看懂2026AI发展](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E7%9C%8B%E6%87%822026AI%E5%8F%91%E5%B1%95) — 781.6万
19. [磨出来的戒指敢不敢戴](https://www.douyin.com/search/%E7%A3%A8%E5%87%BA%E6%9D%A5%E7%9A%84%E6%88%92%E6%8C%87%E6%95%A2%E4%B8%8D%E6%95%A2%E6%88%B4) — 781.4万
20. [我的2026再见啦](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%86%8D%E8%A7%81%E5%95%A6) — 780.4万
21. [虞书欣在今天好好吃好开心](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%9C%A8%E4%BB%8A%E5%A4%A9%E5%A5%BD%E5%A5%BD%E5%90%83%E5%A5%BD%E5%BC%80%E5%BF%83) — 780.1万
22. [王者新赛季法师版天衡剑玩法](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E8%B5%9B%E5%AD%A3%E6%B3%95%E5%B8%88%E7%89%88%E5%A4%A9%E8%A1%A1%E5%89%91%E7%8E%A9%E6%B3%95) — 776.2万
23. [展博 我也有勇气跳过很多东西了](https://www.douyin.com/search/%E5%B1%95%E5%8D%9A%20%E6%88%91%E4%B9%9F%E6%9C%89%E5%8B%87%E6%B0%94%E8%B7%B3%E8%BF%87%E5%BE%88%E5%A4%9A%E4%B8%9C%E8%A5%BF%E4%BA%86) — 775.3万
24. [跨年专属美味请趁热签收](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E4%B8%93%E5%B1%9E%E7%BE%8E%E5%91%B3%E8%AF%B7%E8%B6%81%E7%83%AD%E7%AD%BE%E6%94%B6) — 775.3万
25. [美顺与长生最快认证爆款剧集](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E6%9C%80%E5%BF%AB%E8%AE%A4%E8%AF%81%E7%88%86%E6%AC%BE%E5%89%A7%E9%9B%86) — 775.2万
26. [孙亚洲为体面气哭冯一骊](https://www.douyin.com/search/%E5%AD%99%E4%BA%9A%E6%B4%B2%E4%B8%BA%E4%BD%93%E9%9D%A2%E6%B0%94%E5%93%AD%E5%86%AF%E4%B8%80%E9%AA%8A) — 775.1万
27. [迎接更好的明天](https://www.douyin.com/search/%E8%BF%8E%E6%8E%A5%E6%9B%B4%E5%A5%BD%E7%9A%84%E6%98%8E%E5%A4%A9) — 774.6万
28. [一口气看完王者S46全调整](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E6%B0%94%E7%9C%8B%E5%AE%8C%E7%8E%8B%E8%80%85S46%E5%85%A8%E8%B0%83%E6%95%B4) — 774.1万
29. [美顺与长生全员方言安利各有风味](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%85%A8%E5%91%98%E6%96%B9%E8%A8%80%E5%AE%89%E5%88%A9%E5%90%84%E6%9C%89%E9%A3%8E%E5%91%B3) — 773.4万
30. [PEL运动会青稚投球三发未中](https://www.douyin.com/search/PEL%E8%BF%90%E5%8A%A8%E4%BC%9A%E9%9D%92%E7%A8%9A%E6%8A%95%E7%90%83%E4%B8%89%E5%8F%91%E6%9C%AA%E4%B8%AD) — 773.4万
31. [我的年度旅途故事](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%97%85%E9%80%94%E6%95%85%E4%BA%8B) — 773.1万
32. [鸣潮公布新角色哀莫西什](https://www.douyin.com/search/%E9%B8%A3%E6%BD%AE%E5%85%AC%E5%B8%83%E6%96%B0%E8%A7%92%E8%89%B2%E5%93%80%E8%8E%AB%E8%A5%BF%E4%BB%80) — 772.6万
33. [美顺与长生观后感来了](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E8%A7%82%E5%90%8E%E6%84%9F%E6%9D%A5%E4%BA%86) — 772.4万
34. [这就是我的日心说](https://www.douyin.com/search/%E8%BF%99%E5%B0%B1%E6%98%AF%E6%88%91%E7%9A%84%E6%97%A5%E5%BF%83%E8%AF%B4) — 772.1万
35. [王者S46新赛季必改操作](https://www.douyin.com/search/%E7%8E%8B%E8%80%85S46%E6%96%B0%E8%B5%9B%E5%AD%A3%E5%BF%85%E6%94%B9%E6%93%8D%E4%BD%9C) — 772万
36. [美顺和婆婆好暖心的相处](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E5%92%8C%E5%A9%86%E5%A9%86%E5%A5%BD%E6%9A%96%E5%BF%83%E7%9A%84%E7%9B%B8%E5%A4%84) — 771.3万
37. [气笑了这枪真开不出来](https://www.douyin.com/search/%E6%B0%94%E7%AC%91%E4%BA%86%E8%BF%99%E6%9E%AA%E7%9C%9F%E5%BC%80%E4%B8%8D%E5%87%BA%E6%9D%A5) — 771.1万
38. [沧州小炒一上桌米饭遭殃了](https://www.douyin.com/search/%E6%B2%A7%E5%B7%9E%E5%B0%8F%E7%82%92%E4%B8%80%E4%B8%8A%E6%A1%8C%E7%B1%B3%E9%A5%AD%E9%81%AD%E6%AE%83%E4%BA%86) — 770.9万
39. [谁能一剁识破这鱼假动作](https://www.douyin.com/search/%E8%B0%81%E8%83%BD%E4%B8%80%E5%89%81%E8%AF%86%E7%A0%B4%E8%BF%99%E9%B1%BC%E5%81%87%E5%8A%A8%E4%BD%9C) — 769.7万
40. [王者新英雄伏鹤教学](https://www.douyin.com/search/%E7%8E%8B%E8%80%85%E6%96%B0%E8%8B%B1%E9%9B%84%E4%BC%8F%E9%B9%A4%E6%95%99%E5%AD%A6) — 768.7万
41. [雪中悍刀行动画故事线解析](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E5%8A%A8%E7%94%BB%E6%95%85%E4%BA%8B%E7%BA%BF%E8%A7%A3%E6%9E%90) — 768.5万
42. [跨年夜跟着烟花环游世界](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E5%A4%9C%E8%B7%9F%E7%9D%80%E7%83%9F%E8%8A%B1%E7%8E%AF%E6%B8%B8%E4%B8%96%E7%95%8C) — 768.4万
43. [自制鬼灭之刃无限城篇终章决战](https://www.douyin.com/search/%E8%87%AA%E5%88%B6%E9%AC%BC%E7%81%AD%E4%B9%8B%E5%88%83%E6%97%A0%E9%99%90%E5%9F%8E%E7%AF%87%E7%BB%88%E7%AB%A0%E5%86%B3%E6%88%98) — 768.3万
44. [晒晒我的年度妆容盘点](https://www.douyin.com/search/%E6%99%92%E6%99%92%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A6%86%E5%AE%B9%E7%9B%98%E7%82%B9) — 767.6万
45. [一口烟火味总结这一年](https://www.douyin.com/search/%E4%B8%80%E5%8F%A3%E7%83%9F%E7%81%AB%E5%91%B3%E6%80%BB%E7%BB%93%E8%BF%99%E4%B8%80%E5%B9%B4) — 767万
46. [我的oc进化史](https://www.douyin.com/search/%E6%88%91%E7%9A%84oc%E8%BF%9B%E5%8C%96%E5%8F%B2) — 766.5万
47. [总结一下我的年度旅游穿搭](https://www.douyin.com/search/%E6%80%BB%E7%BB%93%E4%B8%80%E4%B8%8B%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%97%85%E6%B8%B8%E7%A9%BF%E6%90%AD) — 766.4万
48. [后会友期大结局解析来了](https://www.douyin.com/search/%E5%90%8E%E4%BC%9A%E5%8F%8B%E6%9C%9F%E5%A4%A7%E7%BB%93%E5%B1%80%E8%A7%A3%E6%9E%90%E6%9D%A5%E4%BA%86) — 766.3万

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

[完整快照](data/latest-hourly.json) · [今日归档](archives/2026-12-30.md)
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
