# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> Cập nhật: **2026-12-31 23:46** (giờ Bắc Kinh)

## Bảng lúc quét

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | 🔥 Trend/Khác | [查收习近平主席的新年祝福](https://www.douyin.com/search/%E6%9F%A5%E6%94%B6%E4%B9%A0%E8%BF%91%E5%B9%B3%E4%B8%BB%E5%B8%AD%E7%9A%84%E6%96%B0%E5%B9%B4%E7%A5%9D%E7%A6%8F) | Nhận lời chúc Tết của Chủ tịch Tập Cận Bình | 1207.3万 |
| 2 | 🔥 Trend/Khác | [习近平：努力建设世界一流军队](https://www.douyin.com/search/%E4%B9%A0%E8%BF%91%E5%B9%B3%EF%BC%9A%E5%8A%AA%E5%8A%9B%E5%BB%BA%E8%AE%BE%E4%B8%96%E7%95%8C%E4%B8%80%E6%B5%81%E5%86%9B%E9%98%9F) | Tập Cận Bình: Nỗ lực xây dựng quân đội đẳng cấp thế giới | 1178.2万 |
| 3 | 🔥 Trend/Khác | [带着热爱和期许一起奔赴2027](https://www.douyin.com/search/%E5%B8%A6%E7%9D%80%E7%83%AD%E7%88%B1%E5%92%8C%E6%9C%9F%E8%AE%B8%E4%B8%80%E8%B5%B7%E5%A5%94%E8%B5%B42027) | Cùng mang theo đam mê và kỳ vọng tiến về 2027 | 1155.1万 |
| 4 | 🔥 Trend/Khác | [2026年最后一天](https://www.douyin.com/search/2026%E5%B9%B4%E6%9C%80%E5%90%8E%E4%B8%80%E5%A4%A9) | Ngày cuối cùng của năm 2026 | 1040.1万 |
| 5 | 🔥 Trend/Khác | [想看看你的跨年IP](https://www.douyin.com/search/%E6%83%B3%E7%9C%8B%E7%9C%8B%E4%BD%A0%E7%9A%84%E8%B7%A8%E5%B9%B4IP) | Muốn xem IP giao thừa của bạn | 923.6万 |
| 6 | 🔥 Trend/Khác | [2027新年贺词金句](https://www.douyin.com/search/2027%E6%96%B0%E5%B9%B4%E8%B4%BA%E8%AF%8D%E9%87%91%E5%8F%A5) | Những câu vàng trong lời chúc năm mới 2027 | 881.6万 |
| 7 | 🔥 Trend/Khác | [新年贺词的暖心话](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E8%B4%BA%E8%AF%8D%E7%9A%84%E6%9A%96%E5%BF%83%E8%AF%9D) | Những lời ấm áp trong lời chúc năm mới | 784.3万 |
| 8 | 🔥 Trend/Khác | [新年贺词为啥元旦前夕发](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E8%B4%BA%E8%AF%8D%E4%B8%BA%E5%95%A5%E5%85%83%E6%97%A6%E5%89%8D%E5%A4%95%E5%8F%91) | Vì sao lời chúc năm mới lại phát trước giao thừa? | 783.2万 |
| 9 | 🔥 Trend/Khác | [古筝弹出千军万马气势](https://www.douyin.com/search/%E5%8F%A4%E7%AD%9D%E5%BC%B9%E5%87%BA%E5%8D%83%E5%86%9B%E4%B8%87%E9%A9%AC%E6%B0%94%E5%8A%BF) | Đàn tranh tấu lên khí thế nghìn quân vạn mã | 779.9万 |
| 10 | 🔥 Trend/Khác | [用BoomClap迎接2027](https://www.douyin.com/search/%E7%94%A8BoomClap%E8%BF%8E%E6%8E%A52027) | Dùng BoomClap đón chào 2027 | 779.5万 |
| 11 | 🎬 Giải trí | [浙江卫视跨年演唱会](https://www.douyin.com/search/%E6%B5%99%E6%B1%9F%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%BC%94%E5%94%B1%E4%BC%9A) | Đêm nhạc giao thừa của Đài Truyền hình Chiết Giang | 779.4万 |
| 12 | 🔥 Trend/Khác | [好好生活的你就很了不起](https://www.douyin.com/search/%E5%A5%BD%E5%A5%BD%E7%94%9F%E6%B4%BB%E7%9A%84%E4%BD%A0%E5%B0%B1%E5%BE%88%E4%BA%86%E4%B8%8D%E8%B5%B7) | Bạn sống tốt đã là tuyệt vời rồi | 778.5万 |
| 13 | 🔥 Trend/Khác | [用十二颗葡萄打开各地跨年美食](https://www.douyin.com/search/%E7%94%A8%E5%8D%81%E4%BA%8C%E9%A2%97%E8%91%A1%E8%90%84%E6%89%93%E5%BC%80%E5%90%84%E5%9C%B0%E8%B7%A8%E5%B9%B4%E7%BE%8E%E9%A3%9F) | Dùng mười hai quả nho khám phá ẩm thực giao thừa khắp nơi | 777.2万 |
| 14 | 🔥 Trend/Khác | [东方跨年盛典](https://www.douyin.com/search/%E4%B8%9C%E6%96%B9%E8%B7%A8%E5%B9%B4%E7%9B%9B%E5%85%B8) | Thịnh điển giao thừa Đông Phương | 776.8万 |
| 15 | 🎬 Giải trí | [江苏卫视跨年演唱会](https://www.douyin.com/search/%E6%B1%9F%E8%8B%8F%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%BC%94%E5%94%B1%E4%BC%9A) | Đêm nhạc giao thừa của Đài Truyền hình Giang Tô | 775.8万 |
| 16 | 🔥 Trend/Khác | [童年老伙计们陪我过新年了](https://www.douyin.com/search/%E7%AB%A5%E5%B9%B4%E8%80%81%E4%BC%99%E8%AE%A1%E4%BB%AC%E9%99%AA%E6%88%91%E8%BF%87%E6%96%B0%E5%B9%B4%E4%BA%86) | Những người bạn thời thơ ấu cùng tôi đón năm mới | 773.7万 |
| 17 | 🔥 Trend/Khác | [过年气氛组炒货已就位](https://www.douyin.com/search/%E8%BF%87%E5%B9%B4%E6%B0%94%E6%B0%9B%E7%BB%84%E7%82%92%E8%B4%A7%E5%B7%B2%E5%B0%B1%E4%BD%8D) | Đội ngũ hạt rang Tết đã sẵn sàng | 773万 |
| 18 | 🔥 Trend/Khác | [埃及舞和法老疼是怎样诞生的](https://www.douyin.com/search/%E5%9F%83%E5%8F%8A%E8%88%9E%E5%92%8C%E6%B3%95%E8%80%81%E7%96%BC%E6%98%AF%E6%80%8E%E6%A0%B7%E8%AF%9E%E7%94%9F%E7%9A%84) | Điệu múa Ai Cập và Pharaoh đau ra đời thế nào? | 772.4万 |
| 19 | 🔥 Trend/Khác | [2027四川卫视国风跨年夜](https://www.douyin.com/search/2027%E5%9B%9B%E5%B7%9D%E5%8D%AB%E8%A7%86%E5%9B%BD%E9%A3%8E%E8%B7%A8%E5%B9%B4%E5%A4%9C) | Đêm giao thừa phong cách Trung Hoa của Đài Truyền hình Tứ Xuyên 2027 | 772.3万 |
| 20 | 🔥 Trend/Khác | [2027跨年文案](https://www.douyin.com/search/2027%E8%B7%A8%E5%B9%B4%E6%96%87%E6%A1%88) | Caption giao thừa 2027 | 771.2万 |
| 21 | 🔥 Trend/Khác | [杨紫东方跨年一会见](https://www.douyin.com/search/%E6%9D%A8%E7%B4%AB%E4%B8%9C%E6%96%B9%E8%B7%A8%E5%B9%B4%E4%B8%80%E4%BC%9A%E8%A7%81) | Dương Tử hẹn gặp ở Giao thừa Đông Phương | 771.1万 |
| 22 | 🔥 Trend/Khác | [我就这样走向2027](https://www.douyin.com/search/%E6%88%91%E5%B0%B1%E8%BF%99%E6%A0%B7%E8%B5%B0%E5%90%912027) | Tôi cứ thế bước vào 2027 | 770.8万 |
| 23 | 🔥 Trend/Khác | [新的一年我们都要快乐幸福](https://www.douyin.com/search/%E6%96%B0%E7%9A%84%E4%B8%80%E5%B9%B4%E6%88%91%E4%BB%AC%E9%83%BD%E8%A6%81%E5%BF%AB%E4%B9%90%E5%B9%B8%E7%A6%8F) | Năm mới chúng ta đều phải vui vẻ hạnh phúc | 770.7万 |
| 24 | 🎬 Giải trí | [陈楚生汕头演唱会](https://www.douyin.com/search/%E9%99%88%E6%A5%9A%E7%94%9F%E6%B1%95%E5%A4%B4%E6%BC%94%E5%94%B1%E4%BC%9A) | Concert của Trần Sở Sinh tại Sán Đầu | 770.7万 |
| 25 | 🔥 Trend/Khác | [雪中悍刀行第六集夯爆了](https://www.douyin.com/search/%E9%9B%AA%E4%B8%AD%E6%82%8D%E5%88%80%E8%A1%8C%E7%AC%AC%E5%85%AD%E9%9B%86%E5%A4%AF%E7%88%86%E4%BA%86) | Tập 6 Tuyết Trung Hãn Đao Hành cực cháy | 770.7万 |
| 26 | 🎬 Giải trí | [张杰跨年演唱会直播](https://www.douyin.com/search/%E5%BC%A0%E6%9D%B0%E8%B7%A8%E5%B9%B4%E6%BC%94%E5%94%B1%E4%BC%9A%E7%9B%B4%E6%92%AD) | Livestream concert giao thừa của Trương Kiệt | 770.3万 |
| 27 | 🔥 Trend/Khác | [和青稚一起跳新年将至手势舞](https://www.douyin.com/search/%E5%92%8C%E9%9D%92%E7%A8%9A%E4%B8%80%E8%B5%B7%E8%B7%B3%E6%96%B0%E5%B9%B4%E5%B0%86%E8%87%B3%E6%89%8B%E5%8A%BF%E8%88%9E) | Cùng Thanh Trĩ nhảy điệu tay mừng năm mới sắp đến | 769.9万 |
| 28 | 🔥 Trend/Khác | [徐若晗就这样du进2027](https://www.douyin.com/search/%E5%BE%90%E8%8B%A5%E6%99%97%E5%B0%B1%E8%BF%99%E6%A0%B7du%E8%BF%9B2027) | Từ Nhược Hàm cứ thế du vào 2027 | 769.7万 |
| 29 | 🔥 Trend/Khác | [跨年高手已解锁新地图](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E9%AB%98%E6%89%8B%E5%B7%B2%E8%A7%A3%E9%94%81%E6%96%B0%E5%9C%B0%E5%9B%BE) | Cao thủ giao thừa đã mở bản đồ mới | 769.2万 |
| 30 | 🔥 Trend/Khác | [隐藏在抖音评论区的神级高中生](https://www.douyin.com/search/%E9%9A%90%E8%97%8F%E5%9C%A8%E6%8A%96%E9%9F%B3%E8%AF%84%E8%AE%BA%E5%8C%BA%E7%9A%84%E7%A5%9E%E7%BA%A7%E9%AB%98%E4%B8%AD%E7%94%9F) | Học sinh cấp ba thần thánh ẩn mình trong phần bình luận Douyin | 768.5万 |
| 31 | 🔥 Trend/Khác | [2027就要吃喝玩乐喜羊羊](https://www.douyin.com/search/2027%E5%B0%B1%E8%A6%81%E5%90%83%E5%96%9D%E7%8E%A9%E4%B9%90%E5%96%9C%E7%BE%8A%E7%BE%8A) | 2027 cứ ăn uống vui chơi cùng Cừu Vui Vẻ | 768.3万 |
| 32 | 🔥 Trend/Khác | [Roblox小镇专属BGM好好哭](https://www.douyin.com/search/Roblox%E5%B0%8F%E9%95%87%E4%B8%93%E5%B1%9EBGM%E5%A5%BD%E5%A5%BD%E5%93%AD) | BGM riêng của thị trấn Roblox làm khóc òa | 768.3万 |
| 33 | 🔥 Trend/Khác | [谁来带带鞠婧祎打超自然](https://www.douyin.com/search/%E8%B0%81%E6%9D%A5%E5%B8%A6%E5%B8%A6%E9%9E%A0%E5%A9%A7%E7%A5%8E%E6%89%93%E8%B6%85%E8%87%AA%E7%84%B6) | Ai dẫn Cúc Tịnh Y chơi Siêu Tự Nhiên nào | 768.2万 |
| 34 | 🔥 Trend/Khác | [欢迎大家来到邓超的朋友圈](https://www.douyin.com/search/%E6%AC%A2%E8%BF%8E%E5%A4%A7%E5%AE%B6%E6%9D%A5%E5%88%B0%E9%82%93%E8%B6%85%E7%9A%84%E6%9C%8B%E5%8F%8B%E5%9C%88) | Chào mừng đến với vòng bạn bè của Đặng Siêu | 768.2万 |
| 35 | 🔥 Trend/Khác | [长生婚后偷偷给美顺家寄钱](https://www.douyin.com/search/%E9%95%BF%E7%94%9F%E5%A9%9A%E5%90%8E%E5%81%B7%E5%81%B7%E7%BB%99%E7%BE%8E%E9%A1%BA%E5%AE%B6%E5%AF%84%E9%92%B1) | Trường Sinh sau kết hôn lén gửi tiền cho nhà Mỹ Thuận | 768.1万 |
| 36 | 🔥 Trend/Khác | [听永乐大钟108响迎新年](https://www.douyin.com/search/%E5%90%AC%E6%B0%B8%E4%B9%90%E5%A4%A7%E9%92%9F108%E5%93%8D%E8%BF%8E%E6%96%B0%E5%B9%B4) | Nghe chuông Vĩnh Lạc 108 tiếng đón năm mới | 767.8万 |
| 37 | 🔥 Trend/Khác | [完美世界帝关之战特别篇开播](https://www.douyin.com/search/%E5%AE%8C%E7%BE%8E%E4%B8%96%E7%95%8C%E5%B8%9D%E5%85%B3%E4%B9%8B%E6%88%98%E7%89%B9%E5%88%AB%E7%AF%87%E5%BC%80%E6%92%AD) | Tập đặc biệt Trận chiến Đế Quan của Thế Giới Hoàn Mỹ lên sóng | 767.7万 |
| 38 | 🎬 Giải trí | [李荣浩广州演唱会](https://www.douyin.com/search/%E6%9D%8E%E8%8D%A3%E6%B5%A9%E5%B9%BF%E5%B7%9E%E6%BC%94%E5%94%B1%E4%BC%9A) | Concert của Lý Vinh Hạo tại Quảng Châu | 767.5万 |
| 39 | 🔥 Trend/Khác | [秋冬古早韩系穿搭发力了](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%8F%A4%E6%97%A9%E9%9F%A9%E7%B3%BB%E7%A9%BF%E6%90%AD%E5%8F%91%E5%8A%9B%E4%BA%86) | Thời trang Hàn cổ điển thu đông lên ngôi | 767.5万 |
| 40 | 🔥 Trend/Khác | [年度国漫混剪](https://www.douyin.com/search/%E5%B9%B4%E5%BA%A6%E5%9B%BD%E6%BC%AB%E6%B7%B7%E5%89%AA) | Tổng hợp hoạt hình Trung Quốc năm nay | 767.4万 |
| 41 | 🔥 Trend/Khác | [福州的跨年邀请函好有人情味](https://www.douyin.com/search/%E7%A6%8F%E5%B7%9E%E7%9A%84%E8%B7%A8%E5%B9%B4%E9%82%80%E8%AF%B7%E5%87%BD%E5%A5%BD%E6%9C%89%E4%BA%BA%E6%83%85%E5%91%B3) | Thư mời giao thừa Phúc Châu thật ấm tình người | 767.4万 |
| 42 | 🔥 Trend/Khác | [大家一起喜洋洋手势舞](https://www.douyin.com/search/%E5%A4%A7%E5%AE%B6%E4%B8%80%E8%B5%B7%E5%96%9C%E6%B4%8B%E6%B4%8B%E6%89%8B%E5%8A%BF%E8%88%9E) | Cùng nhau nhảy điệu tay Cừu Vui Vẻ | 767.1万 |
| 43 | 🔥 Trend/Khác | [精灵坠崖的银河与蓝海](https://www.douyin.com/search/%E7%B2%BE%E7%81%B5%E5%9D%A0%E5%B4%96%E7%9A%84%E9%93%B6%E6%B2%B3%E4%B8%8E%E8%93%9D%E6%B5%B7) | Dải Ngân Hà và biển xanh ở vách đá tiên | 766.6万 |
| 44 | 🔥 Trend/Khác | [留下一句告别](https://www.douyin.com/search/%E7%95%99%E4%B8%8B%E4%B8%80%E5%8F%A5%E5%91%8A%E5%88%AB) | Để lại một câu tạm biệt | 766.6万 |
| 45 | 🔥 Trend/Khác | [猫耳帽配双摄可爱双倍暴击](https://www.douyin.com/search/%E7%8C%AB%E8%80%B3%E5%B8%BD%E9%85%8D%E5%8F%8C%E6%91%84%E5%8F%AF%E7%88%B1%E5%8F%8C%E5%80%8D%E6%9A%B4%E5%87%BB) | Mũ tai mèo kết hợp camera kép, dễ thương nhân đôi | 766.1万 |
| 46 | 🔥 Trend/Khác | [方圆脸必学修容思路](https://www.douyin.com/search/%E6%96%B9%E5%9C%86%E8%84%B8%E5%BF%85%E5%AD%A6%E4%BF%AE%E5%AE%B9%E6%80%9D%E8%B7%AF) | Bí quyết trang điểm khối cho mặt vuông tròn | 766万 |
| 47 | 🔥 Trend/Khác | [晒出我的年度好衣服](https://www.douyin.com/search/%E6%99%92%E5%87%BA%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A5%BD%E8%A1%A3%E6%9C%8D) | Khoe bộ đồ đẹp nhất năm của tôi | 765.7万 |

## Độ hot cao nhất trong ngày

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | 🔥 Trend/Khác | [查收习近平主席的新年祝福](https://www.douyin.com/search/%E6%9F%A5%E6%94%B6%E4%B9%A0%E8%BF%91%E5%B9%B3%E4%B8%BB%E5%B8%AD%E7%9A%84%E6%96%B0%E5%B9%B4%E7%A5%9D%E7%A6%8F) | Nhận lời chúc Tết của Chủ tịch Tập Cận Bình | 1207.3万 |
| 2 | 🔥 Trend/Khác | [习近平：努力建设世界一流军队](https://www.douyin.com/search/%E4%B9%A0%E8%BF%91%E5%B9%B3%EF%BC%9A%E5%8A%AA%E5%8A%9B%E5%BB%BA%E8%AE%BE%E4%B8%96%E7%95%8C%E4%B8%80%E6%B5%81%E5%86%9B%E9%98%9F) | Tập Cận Bình: Nỗ lực xây dựng quân đội đẳng cấp thế giới | 1178.2万 |
| 3 | 🔥 Trend/Khác | [总台央视跨年晚会来了](https://www.douyin.com/search/%E6%80%BB%E5%8F%B0%E5%A4%AE%E8%A7%86%E8%B7%A8%E5%B9%B4%E6%99%9A%E4%BC%9A%E6%9D%A5%E4%BA%86) | Đêm nhạc giao thừa của Đài Truyền hình Trung ương đến rồi | 1157.1万 |
| 4 | 🔥 Trend/Khác | [带着热爱和期许一起奔赴2027](https://www.douyin.com/search/%E5%B8%A6%E7%9D%80%E7%83%AD%E7%88%B1%E5%92%8C%E6%9C%9F%E8%AE%B8%E4%B8%80%E8%B5%B7%E5%A5%94%E8%B5%B42027) | Cùng mang theo đam mê và kỳ vọng tiến về 2027 | 1155.1万 |
| 5 | 🔥 Trend/Khác | [2026年最后一天](https://www.douyin.com/search/2026%E5%B9%B4%E6%9C%80%E5%90%8E%E4%B8%80%E5%A4%A9) | Ngày cuối cùng của năm 2026 | 1152.6万 |
| 6 | 🔥 Trend/Khác | [明年“国补”继续](https://www.douyin.com/search/%E6%98%8E%E5%B9%B4%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D%E7%BB%A7%E7%BB%AD) | Năm sau 'trợ cấp quốc gia' vẫn tiếp tục | 1143.9万 |
| 7 | 🔥 Trend/Khác | [2027全国两会召开时间](https://www.douyin.com/search/2027%E5%85%A8%E5%9B%BD%E4%B8%A4%E4%BC%9A%E5%8F%AC%E5%BC%80%E6%97%B6%E9%97%B4) | Thời gian diễn ra Lưỡng hội toàn quốc 2027 | 1131.6万 |
| 8 | 🔥 Trend/Khác | [再见2026你好2027](https://www.douyin.com/search/%E5%86%8D%E8%A7%812026%E4%BD%A0%E5%A5%BD2027) | Tạm biệt 2026, xin chào 2027 | 1129.8万 |
| 9 | ⚽ Thể thao | [浓眉加盟勇士](https://www.douyin.com/search/%E6%B5%93%E7%9C%89%E5%8A%A0%E7%9B%9F%E5%8B%87%E5%A3%AB) | Anthony Davis gia nhập Warriors | 1120.6万 |
| 10 | 🔥 Trend/Khác | [后来就2027了](https://www.douyin.com/search/%E5%90%8E%E6%9D%A5%E5%B0%B12027%E4%BA%86) | Sau đó đã là 2027 rồi | 1113万 |
| 11 | 🔥 Trend/Khác | [节前消费市场热起来了](https://www.douyin.com/search/%E8%8A%82%E5%89%8D%E6%B6%88%E8%B4%B9%E5%B8%82%E5%9C%BA%E7%83%AD%E8%B5%B7%E6%9D%A5%E4%BA%86) | Thị trường tiêu dùng trước Tết đã nóng lên | 1107.7万 |
| 12 | 🔥 Trend/Khác | [我的2026年终总结](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm 2026 của tôi | 1104.8万 |
| 13 | 🔥 Trend/Khác | [2027KPL春季赛开战](https://www.douyin.com/search/2027KPL%E6%98%A5%E5%AD%A3%E8%B5%9B%E5%BC%80%E6%88%98) | KPL mùa xuân 2027 khai chiến | 1059.7万 |
| 14 | 🔥 Trend/Khác | [古巴驻华大使感谢中方支持](https://www.douyin.com/search/%E5%8F%A4%E5%B7%B4%E9%A9%BB%E5%8D%8E%E5%A4%A7%E4%BD%BF%E6%84%9F%E8%B0%A2%E4%B8%AD%E6%96%B9%E6%94%AF%E6%8C%81) | Đại sứ Cuba tại Trung Quốc cảm ơn sự ủng hộ của Trung Quốc | 1058.9万 |
| 15 | ⚽ Thể thao | [追梦结束14年勇士生涯](https://www.douyin.com/search/%E8%BF%BD%E6%A2%A6%E7%BB%93%E6%9D%9F14%E5%B9%B4%E5%8B%87%E5%A3%AB%E7%94%9F%E6%B6%AF) | Giấc mơ khép lại, 14 năm sự nghiệp Warriors | 1054.6万 |
| 16 | 🔥 Trend/Khác | [展示我的跨年穿搭](https://www.douyin.com/search/%E5%B1%95%E7%A4%BA%E6%88%91%E7%9A%84%E8%B7%A8%E5%B9%B4%E7%A9%BF%E6%90%AD) | Khoe trang phục giao thừa của tôi | 1054.6万 |
| 17 | 🔥 Trend/Khác | [2027就要吃喝玩乐喜羊羊](https://www.douyin.com/search/2027%E5%B0%B1%E8%A6%81%E5%90%83%E5%96%9D%E7%8E%A9%E4%B9%90%E5%96%9C%E7%BE%8A%E7%BE%8A) | 2027 cứ ăn uống vui chơi cùng Cừu Vui Vẻ | 1047.8万 |
| 18 | 🔥 Trend/Khác | [听永乐大钟108响迎新年](https://www.douyin.com/search/%E5%90%AC%E6%B0%B8%E4%B9%90%E5%A4%A7%E9%92%9F108%E5%93%8D%E8%BF%8E%E6%96%B0%E5%B9%B4) | Nghe chuông Vĩnh Lạc 108 tiếng đón năm mới | 943.6万 |
| 19 | 🔥 Trend/Khác | [1月8日24时油价预计上调](https://www.douyin.com/search/1%E6%9C%888%E6%97%A524%E6%97%B6%E6%B2%B9%E4%BB%B7%E9%A2%84%E8%AE%A1%E4%B8%8A%E8%B0%83) | Dự kiến giá xăng tăng từ 24h ngày 8/1 | 941.9万 |
| 20 | 🔥 Trend/Khác | [原来跨年许愿真的有用](https://www.douyin.com/search/%E5%8E%9F%E6%9D%A5%E8%B7%A8%E5%B9%B4%E8%AE%B8%E6%84%BF%E7%9C%9F%E7%9A%84%E6%9C%89%E7%94%A8) | Hóa ra ước nguyện giao thừa thật sự linh nghiệm | 940.1万 |
| 21 | 🔥 Trend/Khác | [我的年度满足时刻](https://www.douyin.com/search/%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E6%BB%A1%E8%B6%B3%E6%97%B6%E5%88%BB) | Khoảnh khắc mãn nguyện trong năm của tôi | 935.4万 |
| 22 | ⚽ Thể thao | [勇士1分险胜火箭](https://www.douyin.com/search/%E5%8B%87%E5%A3%AB1%E5%88%86%E9%99%A9%E8%83%9C%E7%81%AB%E7%AE%AD) | Warriors thắng Rockets 1 điểm nghẹt thở | 933.9万 |
| 23 | 🔥 Trend/Khác | [用十二颗葡萄打开各地跨年美食](https://www.douyin.com/search/%E7%94%A8%E5%8D%81%E4%BA%8C%E9%A2%97%E8%91%A1%E8%90%84%E6%89%93%E5%BC%80%E5%90%84%E5%9C%B0%E8%B7%A8%E5%B9%B4%E7%BE%8E%E9%A3%9F) | Dùng mười hai quả nho khám phá ẩm thực giao thừa khắp nơi | 933.7万 |
| 24 | 🔥 Trend/Khác | [年末将至请健康请幸福请顺利](https://www.douyin.com/search/%E5%B9%B4%E6%9C%AB%E5%B0%86%E8%87%B3%E8%AF%B7%E5%81%A5%E5%BA%B7%E8%AF%B7%E5%B9%B8%E7%A6%8F%E8%AF%B7%E9%A1%BA%E5%88%A9) | Cuối năm rồi, chúc sức khỏe, hạnh phúc, thuận lợi | 933.5万 |
| 25 | 🔥 Trend/Khác | [2026这本书读到了结尾](https://www.douyin.com/search/2026%E8%BF%99%E6%9C%AC%E4%B9%A6%E8%AF%BB%E5%88%B0%E4%BA%86%E7%BB%93%E5%B0%BE) | Cuốn sách 2026 đã đọc đến trang cuối | 933.2万 |
| 26 | 🔥 Trend/Khác | [湖南耒阳供水注入有害物质系谣言](https://www.douyin.com/search/%E6%B9%96%E5%8D%97%E8%80%92%E9%98%B3%E4%BE%9B%E6%B0%B4%E6%B3%A8%E5%85%A5%E6%9C%89%E5%AE%B3%E7%89%A9%E8%B4%A8%E7%B3%BB%E8%B0%A3%E8%A8%80) | Tin đồn nước ở Lỗi Dương, Hồ Nam bị nhiễm chất độc hại là tin giả | 932.9万 |
| 27 | 🔥 Trend/Khác | [福建省纪委原书记魏晓奎被查](https://www.douyin.com/search/%E7%A6%8F%E5%BB%BA%E7%9C%81%E7%BA%AA%E5%A7%94%E5%8E%9F%E4%B9%A6%E8%AE%B0%E9%AD%8F%E6%99%93%E5%A5%8E%E8%A2%AB%E6%9F%A5) | Nguyên Bí thư Ủy ban Kiểm tra Kỷ luật tỉnh Phúc Kiến Ngụy Hiểu Khu bị điều tra | 931万 |
| 28 | 📰 Thời sự | [详解2027年“国补”政策](https://www.douyin.com/search/%E8%AF%A6%E8%A7%A32027%E5%B9%B4%E2%80%9C%E5%9B%BD%E8%A1%A5%E2%80%9D%E6%94%BF%E7%AD%96) | Giải thích chi tiết chính sách 'trợ cấp quốc gia' năm 2027 | 929.8万 |
| 29 | 🎮 Game/Anime | [愤怒的小鸟游戏上线](https://www.douyin.com/search/%E6%84%A4%E6%80%92%E7%9A%84%E5%B0%8F%E9%B8%9F%E6%B8%B8%E6%88%8F%E4%B8%8A%E7%BA%BF) | Game Angry Birds lên sóng | 929.6万 |
| 30 | 🔥 Trend/Khác | [隐藏在抖音评论区的神级高中生](https://www.douyin.com/search/%E9%9A%90%E8%97%8F%E5%9C%A8%E6%8A%96%E9%9F%B3%E8%AF%84%E8%AE%BA%E5%8C%BA%E7%9A%84%E7%A5%9E%E7%BA%A7%E9%AB%98%E4%B8%AD%E7%94%9F) | Học sinh cấp ba thần thánh ẩn mình trong phần bình luận Douyin | 928.9万 |
| 31 | 🔥 Trend/Khác | [2026年度回忆录](https://www.douyin.com/search/2026%E5%B9%B4%E5%BA%A6%E5%9B%9E%E5%BF%86%E5%BD%95) | Hồi ký 2026 của tôi | 924.5万 |
| 32 | 🔥 Trend/Khác | [想看看你的跨年IP](https://www.douyin.com/search/%E6%83%B3%E7%9C%8B%E7%9C%8B%E4%BD%A0%E7%9A%84%E8%B7%A8%E5%B9%B4IP) | Muốn xem IP giao thừa của bạn | 923.6万 |
| 33 | 🔥 Trend/Khác | [元旦高速不免费](https://www.douyin.com/search/%E5%85%83%E6%97%A6%E9%AB%98%E9%80%9F%E4%B8%8D%E5%85%8D%E8%B4%B9) | Cao tốc không miễn phí dịp Tết Dương lịch | 919.7万 |
| 34 | 🔥 Trend/Khác | [生成你的专属食物网名](https://www.douyin.com/search/%E7%94%9F%E6%88%90%E4%BD%A0%E7%9A%84%E4%B8%93%E5%B1%9E%E9%A3%9F%E7%89%A9%E7%BD%91%E5%90%8D) | Tạo tên mạng món ăn độc quyền của bạn | 916.5万 |
| 35 | 🔥 Trend/Khác | [小蛋糕才是糕手跨年硬通货](https://www.douyin.com/search/%E5%B0%8F%E8%9B%8B%E7%B3%95%E6%89%8D%E6%98%AF%E7%B3%95%E6%89%8B%E8%B7%A8%E5%B9%B4%E7%A1%AC%E9%80%9A%E8%B4%A7) | Bánh kem nhỏ mới là hàng cứng giao thừa của cao thủ | 914.6万 |
| 36 | 🔥 Trend/Khác | [跨年的烟火绽放天空](https://www.douyin.com/search/%E8%B7%A8%E5%B9%B4%E7%9A%84%E7%83%9F%E7%81%AB%E7%BB%BD%E6%94%BE%E5%A4%A9%E7%A9%BA) | Pháo hoa giao thừa nở rộ trên bầu trời | 911万 |
| 37 | 🔥 Trend/Khác | [吃上懒羊羊同款青草蛋糕](https://www.douyin.com/search/%E5%90%83%E4%B8%8A%E6%87%92%E7%BE%8A%E7%BE%8A%E5%90%8C%E6%AC%BE%E9%9D%92%E8%8D%89%E8%9B%8B%E7%B3%95) | Ăn bánh cỏ xanh giống Lười Biếng | 908.4万 |
| 38 | 🔥 Trend/Khác | [吴克群黄毛回村过年发红包](https://www.douyin.com/search/%E5%90%B4%E5%85%8B%E7%BE%A4%E9%BB%84%E6%AF%9B%E5%9B%9E%E6%9D%91%E8%BF%87%E5%B9%B4%E5%8F%91%E7%BA%A2%E5%8C%85) | Ngô Khắc Quần tóc vàng về quê phát lì xì Tết | 907.5万 |
| 39 | 🔥 Trend/Khác | [利物浦5:2逆转维拉](https://www.douyin.com/search/%E5%88%A9%E7%89%A9%E6%B5%A65:2%E9%80%86%E8%BD%AC%E7%BB%B4%E6%8B%89) | Liverpool lội ngược dòng 5-2 trước Villa | 896.5万 |
| 40 | 🔥 Trend/Khác | [人类是由大辣椒进化而来的](https://www.douyin.com/search/%E4%BA%BA%E7%B1%BB%E6%98%AF%E7%94%B1%E5%A4%A7%E8%BE%A3%E6%A4%92%E8%BF%9B%E5%8C%96%E8%80%8C%E6%9D%A5%E7%9A%84) | Loài người tiến hóa từ ớt lớn | 887.6万 |
| 41 | 🔥 Trend/Khác | [我的2026再见啦](https://www.douyin.com/search/%E6%88%91%E7%9A%842026%E5%86%8D%E8%A7%81%E5%95%A6) | Tạm biệt 2026 của tôi | 882.4万 |
| 42 | 🔥 Trend/Khác | [2027新年贺词金句](https://www.douyin.com/search/2027%E6%96%B0%E5%B9%B4%E8%B4%BA%E8%AF%8D%E9%87%91%E5%8F%A5) | Những câu vàng trong lời chúc năm mới 2027 | 881.6万 |
| 43 | 🔥 Trend/Khác | [过年气氛组炒货已就位](https://www.douyin.com/search/%E8%BF%87%E5%B9%B4%E6%B0%94%E6%B0%9B%E7%BB%84%E7%82%92%E8%B4%A7%E5%B7%B2%E5%B0%B1%E4%BD%8D) | Đội ngũ hạt rang Tết đã sẵn sàng | 879万 |
| 44 | 🔥 Trend/Khác | [晒出我的年度好衣服](https://www.douyin.com/search/%E6%99%92%E5%87%BA%E6%88%91%E7%9A%84%E5%B9%B4%E5%BA%A6%E5%A5%BD%E8%A1%A3%E6%9C%8D) | Khoe bộ đồ đẹp nhất năm của tôi | 870万 |
| 45 | 🔥 Trend/Khác | [美顺与长生过日子CP进行曲](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E8%BF%87%E6%97%A5%E5%AD%90CP%E8%BF%9B%E8%A1%8C%E6%9B%B2) | Khúc ca CP Mỹ Thuận và Trường Sinh sống cùng nhau | 832.3万 |
| 46 | 🔥 Trend/Khác | [美顺与长生好立体的群像](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%A5%BD%E7%AB%8B%E4%BD%93%E7%9A%84%E7%BE%A4%E5%83%8F) | Quần tượng Mỹ Thuận và Trường Sinh thật sống động | 830.2万 |
| 47 | 🔥 Trend/Khác | [虞书欣在今天好好吃好开心](https://www.douyin.com/search/%E8%99%9E%E4%B9%A6%E6%AC%A3%E5%9C%A8%E4%BB%8A%E5%A4%A9%E5%A5%BD%E5%A5%BD%E5%90%83%E5%A5%BD%E5%BC%80%E5%BF%83) | Ngu Thư Hân hôm nay ăn ngon thật vui | 826.1万 |
| 48 | 🔥 Trend/Khác | [董宇辉跨年乐享会回忆里持续](https://www.douyin.com/search/%E8%91%A3%E5%AE%87%E8%BE%89%E8%B7%A8%E5%B9%B4%E4%B9%90%E4%BA%AB%E4%BC%9A%E5%9B%9E%E5%BF%86%E9%87%8C%E6%8C%81%E7%BB%AD) | Đêm nhạc giao thừa của Đổng Vũ Huy tiếp tục trong hồi ức | 788万 |
| 49 | 🔥 Trend/Khác | [新年贺词的暖心话](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E8%B4%BA%E8%AF%8D%E7%9A%84%E6%9A%96%E5%BF%83%E8%AF%9D) | Những lời ấm áp trong lời chúc năm mới | 784.3万 |
| 50 | 🔥 Trend/Khác | [人脉哥吴伯滔byebye2026来了](https://www.douyin.com/search/%E4%BA%BA%E8%84%89%E5%93%A5%E5%90%B4%E4%BC%AF%E6%BB%94byebye2026%E6%9D%A5%E4%BA%86) | Anh Mạng Nhân Mạch Ngô Bá Thao byebye 2026 đến rồi | 783.8万 |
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
