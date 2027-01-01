# 热搜爬虫
- cào top 50 lượt tim kiếm hót nhất , weibo, douyin, tiểu hồng thư 

抓取**微博、抖音、小红书**热榜，输出统一结构的 JSON 快照。仓库自带两条发布链路：

- **实时**：用仓库内置的 Cloudflare Worker 每 10 分钟触发一次 GitHub Actions，把最新榜单发布到 GitHub Pages。
- **归档**：每小时把快照、日报和 README 提交回仓库，仓库本身就是一份可检索的热搜历史。

[![crawl](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/crawl.yml)
[![live](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml/badge.svg)](https://github.com/solarhell/hot-search-crawler/actions/workflows/live.yml)

**实时 JSON**：<https://solarhell.github.io/hot-search-crawler/latest.json>

<!-- BEGIN HOTSEARCH -->
> Cập nhật: **2027-01-02 02:33** (giờ Bắc Kinh)

## Bảng lúc quét

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | 🔥 Trend/Khác | [军人家属证正式启用](https://www.douyin.com/search/%E5%86%9B%E4%BA%BA%E5%AE%B6%E5%B1%9E%E8%AF%81%E6%AD%A3%E5%BC%8F%E5%90%AF%E7%94%A8) | Chính thức triển khai giấy chứng nhận thân nhân quân nhân | 1183.4万 |
| 2 | 🔥 Trend/Khác | [羊年当然要做小羊美甲](https://www.douyin.com/search/%E7%BE%8A%E5%B9%B4%E5%BD%93%E7%84%B6%E8%A6%81%E5%81%9A%E5%B0%8F%E7%BE%8A%E7%BE%8E%E7%94%B2) | Năm Dê tất nhiên phải làm móng tay hình cừu con | 1170.5万 |
| 3 | 🔥 Trend/Khác | [足迹2026](https://www.douyin.com/search/%E8%B6%B3%E8%BF%B92026) | Dấu chân 2026 | 1137.9万 |
| 4 | 🔥 Trend/Khác | [北京首钢95:78上海久事](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E9%A6%96%E9%92%A295:78%E4%B8%8A%E6%B5%B7%E4%B9%85%E4%BA%8B) | Bắc Kinh Shougang 95:78 Thượng Hải Jiushi | 1136.9万 |
| 5 | 🔥 Trend/Khác | [2027年的第一条祝福](https://www.douyin.com/search/2027%E5%B9%B4%E7%9A%84%E7%AC%AC%E4%B8%80%E6%9D%A1%E7%A5%9D%E7%A6%8F) | Lời chúc đầu tiên năm 2027 | 1073.2万 |
| 6 | 🔥 Trend/Khác | [恭喜你刷到我2027第一条抖音](https://www.douyin.com/search/%E6%81%AD%E5%96%9C%E4%BD%A0%E5%88%B7%E5%88%B0%E6%88%912027%E7%AC%AC%E4%B8%80%E6%9D%A1%E6%8A%96%E9%9F%B3) | Chúc mừng bạn đã lướt đến Douyin đầu tiên năm 2027 của tôi | 1066.1万 |
| 7 | 🔥 Trend/Khác | [2027向好吃的方向发展](https://www.douyin.com/search/2027%E5%90%91%E5%A5%BD%E5%90%83%E7%9A%84%E6%96%B9%E5%90%91%E5%8F%91%E5%B1%95) | Năm 2027 phát triển theo hướng đồ ăn ngon | 950.3万 |
| 8 | 🔥 Trend/Khác | [有缘无份 这结局我认](https://www.douyin.com/search/%E6%9C%89%E7%BC%98%E6%97%A0%E4%BB%BD%20%E8%BF%99%E7%BB%93%E5%B1%80%E6%88%91%E8%AE%A4) | Có duyên không phận, kết cục này tôi nhận | 944.5万 |
| 9 | 🔥 Trend/Khác | [写给你的新年信](https://www.douyin.com/search/%E5%86%99%E7%BB%99%E4%BD%A0%E7%9A%84%E6%96%B0%E5%B9%B4%E4%BF%A1) | Lá thư năm mới viết cho bạn | 943.8万 |
| 10 | 🔥 Trend/Khác | [地球村的不扫兴接力跨年](https://www.douyin.com/search/%E5%9C%B0%E7%90%83%E6%9D%91%E7%9A%84%E4%B8%8D%E6%89%AB%E5%85%B4%E6%8E%A5%E5%8A%9B%E8%B7%A8%E5%B9%B4) | Lễ chuyền tay không nhạt nhòa đón năm mới toàn cầu | 943.3万 |
| 11 | 🔥 Trend/Khác | [新年启新程 开篇先清朗](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E5%90%AF%E6%96%B0%E7%A8%8B%20%E5%BC%80%E7%AF%87%E5%85%88%E6%B8%85%E6%9C%97) | Năm mới khởi hành mới, mở đầu trong sáng | 942.2万 |
| 12 | 🔥 Trend/Khác | [交换新年旅行愿望清单](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E6%96%B0%E5%B9%B4%E6%97%85%E8%A1%8C%E6%84%BF%E6%9C%9B%E6%B8%85%E5%8D%95) | Trao đổi danh sách nguyện vọng du lịch năm mới | 942万 |
| 13 | 🔥 Trend/Khác | [隐瞒之事大结局](https://www.douyin.com/search/%E9%9A%90%E7%9E%92%E4%B9%8B%E4%BA%8B%E5%A4%A7%E7%BB%93%E5%B1%80) | Đại kết cục của Những Điều Che Giấu | 939.3万 |
| 14 | 🔥 Trend/Khác | [我们生活在南京挺好看的](https://www.douyin.com/search/%E6%88%91%E4%BB%AC%E7%94%9F%E6%B4%BB%E5%9C%A8%E5%8D%97%E4%BA%AC%E6%8C%BA%E5%A5%BD%E7%9C%8B%E7%9A%84) | Chúng tôi sống ở Nam Kinh thật hay | 936.2万 |
| 15 | 🔥 Trend/Khác | [时间在倒数你在左右](https://www.douyin.com/search/%E6%97%B6%E9%97%B4%E5%9C%A8%E5%80%92%E6%95%B0%E4%BD%A0%E5%9C%A8%E5%B7%A6%E5%8F%B3) | Thời gian đang đếm ngược, bạn ở bên trái phải | 933.6万 |
| 16 | 🔥 Trend/Khác | [新年给大家跳一个Good News](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E7%BB%99%E5%A4%A7%E5%AE%B6%E8%B7%B3%E4%B8%80%E4%B8%AAGood%20News) | Năm mới nhảy tặng mọi người một điệu Good News | 921.5万 |
| 17 | 💻 Công nghệ | [安徽卫视跨年全员AI](https://www.douyin.com/search/%E5%AE%89%E5%BE%BD%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4%E5%85%A8%E5%91%98AI) | Đài An Huy đêm giao thừa toàn bộ AI | 920.3万 |
| 18 | 📰 Thời sự | [法院裁定恒大地产集团破产](https://www.douyin.com/search/%E6%B3%95%E9%99%A2%E8%A3%81%E5%AE%9A%E6%81%92%E5%A4%A7%E5%9C%B0%E4%BA%A7%E9%9B%86%E5%9B%A2%E7%A0%B4%E4%BA%A7) | Tòa án phán quyết Tập đoàn Bất động sản Hằng Đại phá sản | 917.6万 |
| 19 | 🔥 Trend/Khác | [哈尔滨跨年烟花下的万人合唱](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E8%B7%A8%E5%B9%B4%E7%83%9F%E8%8A%B1%E4%B8%8B%E7%9A%84%E4%B8%87%E4%BA%BA%E5%90%88%E5%94%B1) | Hát đồng ca dưới pháo hoa đêm giao thừa Cáp Nhĩ Tân | 916.6万 |
| 20 | 🔥 Trend/Khác | [全员进入紧身牛仔裤时代](https://www.douyin.com/search/%E5%85%A8%E5%91%98%E8%BF%9B%E5%85%A5%E7%B4%A7%E8%BA%AB%E7%89%9B%E4%BB%94%E8%A3%A4%E6%97%B6%E4%BB%A3) | Toàn bộ bước vào thời đại quần jeans bó | 914.3万 |
| 21 | 🔥 Trend/Khác | [百young非遗展闪现泉州](https://www.douyin.com/search/%E7%99%BEyoung%E9%9D%9E%E9%81%97%E5%B1%95%E9%97%AA%E7%8E%B0%E6%B3%89%E5%B7%9E) | Triển lãm di sản phi vật thể trăm young lóe sáng Tuyền Châu | 913.2万 |
| 22 | 🔥 Trend/Khác | [2027年第一场升旗仪式](https://www.douyin.com/search/2027%E5%B9%B4%E7%AC%AC%E4%B8%80%E5%9C%BA%E5%8D%87%E6%97%97%E4%BB%AA%E5%BC%8F) | Lễ chào cờ đầu tiên năm 2027 | 912.9万 |
| 23 | 🔥 Trend/Khác | [张泉灵对话天蚕土豆](https://www.douyin.com/search/%E5%BC%A0%E6%B3%89%E7%81%B5%E5%AF%B9%E8%AF%9D%E5%A4%A9%E8%9A%95%E5%9C%9F%E8%B1%86) | Trương Tuyền Linh trò chuyện với Thiên Tằm Thổ Đậu | 912.7万 |
| 24 | 🔥 Trend/Khác | [王钰栋先租后买加盟中日德兰](https://www.douyin.com/search/%E7%8E%8B%E9%92%B0%E6%A0%8B%E5%85%88%E7%A7%9F%E5%90%8E%E4%B9%B0%E5%8A%A0%E7%9B%9F%E4%B8%AD%E6%97%A5%E5%BE%B7%E5%85%B0) | Vương Ngọc Đống cho mượn trước mua sau gia nhập Midtjylland | 911.8万 |
| 25 | 🔥 Trend/Khác | [蔡徐坤2027神图首发](https://www.douyin.com/search/%E8%94%A1%E5%BE%90%E5%9D%A42027%E7%A5%9E%E5%9B%BE%E9%A6%96%E5%8F%91) | Thần đồ 2027 của Thái Từ Khôn ra mắt | 908.1万 |
| 26 | 🎬 Giải trí | [陈奕迅空降刘德华香港演唱会](https://www.douyin.com/search/%E9%99%88%E5%A5%95%E8%BF%85%E7%A9%BA%E9%99%8D%E5%88%98%E5%BE%B7%E5%8D%8E%E9%A6%99%E6%B8%AF%E6%BC%94%E5%94%B1%E4%BC%9A) | Trần Dịch Tấn bất ngờ xuất hiện tại concert Hồng Kông của Lưu Đức Hoa | 904.7万 |
| 27 | 🔥 Trend/Khác | [2027年元旦祝福语](https://www.douyin.com/search/2027%E5%B9%B4%E5%85%83%E6%97%A6%E7%A5%9D%E7%A6%8F%E8%AF%AD) | Lời chúc Tết Dương lịch năm 2027 | 857.6万 |
| 28 | 🔥 Trend/Khác | [今天没作业笑了就作废](https://www.douyin.com/search/%E4%BB%8A%E5%A4%A9%E6%B2%A1%E4%BD%9C%E4%B8%9A%E7%AC%91%E4%BA%86%E5%B0%B1%E4%BD%9C%E5%BA%9F) | Hôm nay không có bài tập, cười là bài tập vô hiệu | 833.7万 |
| 29 | 🔥 Trend/Khác | [赵露思的年终总结](https://www.douyin.com/search/%E8%B5%B5%E9%9C%B2%E6%80%9D%E7%9A%84%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm của Triệu Lộ Tư | 827.4万 |
| 30 | 🔥 Trend/Khác | [美顺与长生回娘家有年味了](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%9B%9E%E5%A8%98%E5%AE%B6%E6%9C%89%E5%B9%B4%E5%91%B3%E4%BA%86) | Mỹ Thuận và Trường Sinh về nhà mẹ đẻ có không khí Tết | 822.1万 |
| 31 | 🔥 Trend/Khác | [迪丽热巴2027神图首发](https://www.douyin.com/search/%E8%BF%AA%E4%B8%BD%E7%83%AD%E5%B7%B42027%E7%A5%9E%E5%9B%BE%E9%A6%96%E5%8F%91) | Thần đồ 2027 của Địch Lệ Nhiệt Ba ra mắt | 800.9万 |
| 32 | 🎬 Giải trí | [电影活久久后劲好大](https://www.douyin.com/search/%E7%94%B5%E5%BD%B1%E6%B4%BB%E4%B9%85%E4%B9%85%E5%90%8E%E5%8A%B2%E5%A5%BD%E5%A4%A7) | Phim Sống Lâu Lâu hậu vị rất mạnh | 800.7万 |
| 33 | 🔥 Trend/Khác | [青稚祝你2027事事如愿](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E7%A5%9D%E4%BD%A02027%E4%BA%8B%E4%BA%8B%E5%A6%82%E6%84%BF) | Thanh Trĩ chúc bạn năm 2027 mọi sự như ý | 782.4万 |
| 34 | 🔥 Trend/Khác | [火旺李志请神嘞名场面](https://www.douyin.com/search/%E7%81%AB%E6%97%BA%E6%9D%8E%E5%BF%97%E8%AF%B7%E7%A5%9E%E5%98%9E%E5%90%8D%E5%9C%BA%E9%9D%A2) | Cảnh thần thánh Hỏa Vượng Lý Chí mời thần | 778.8万 |
| 35 | 🔥 Trend/Khác | [王源逗我新年第一笑](https://www.douyin.com/search/%E7%8E%8B%E6%BA%90%E9%80%97%E6%88%91%E6%96%B0%E5%B9%B4%E7%AC%AC%E4%B8%80%E7%AC%91) | Vương Nguyên chọc tôi cười đầu năm | 778.8万 |
| 36 | 🔥 Trend/Khác | [和石昊一起切大号迎新年](https://www.douyin.com/search/%E5%92%8C%E7%9F%B3%E6%98%8A%E4%B8%80%E8%B5%B7%E5%88%87%E5%A4%A7%E5%8F%B7%E8%BF%8E%E6%96%B0%E5%B9%B4) | Cùng Thạch Hạo cắt đại hào đón năm mới | 778.1万 |
| 37 | 🔥 Trend/Khác | [贝儿颜人中跨年合唱](https://www.douyin.com/search/%E8%B4%9D%E5%84%BF%E9%A2%9C%E4%BA%BA%E4%B8%AD%E8%B7%A8%E5%B9%B4%E5%90%88%E5%94%B1) | Belle và Yan Renzhong hát hợp xướng đêm giao thừa | 775.3万 |
| 38 | 🎮 Game/Anime | [火影手游百战忍者限时返场](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E6%89%8B%E6%B8%B8%E7%99%BE%E6%88%98%E5%BF%8D%E8%80%85%E9%99%90%E6%97%B6%E8%BF%94%E5%9C%BA) | Ninja bách chiến trong game Naruto Mobile trở lại giới hạn thời gian | 775.1万 |
| 39 | 🔥 Trend/Khác | [哈利法塔烟花秀堪称一绝](https://www.douyin.com/search/%E5%93%88%E5%88%A9%E6%B3%95%E5%A1%94%E7%83%9F%E8%8A%B1%E7%A7%80%E5%A0%AA%E7%A7%B0%E4%B8%80%E7%BB%9D) | Màn pháo hoa Burj Khalifa được ca ngợi tuyệt đỉnh | 774.4万 |
| 40 | 🔥 Trend/Khác | [第五人格就这样跨进2027](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E5%B0%B1%E8%BF%99%E6%A0%B7%E8%B7%A8%E8%BF%9B2027) | Identity V cứ thế bước vào năm 2027 | 774.3万 |
| 41 | 🔥 Trend/Khác | [万宁日月湾烟花太震撼了](https://www.douyin.com/search/%E4%B8%87%E5%AE%81%E6%97%A5%E6%9C%88%E6%B9%BE%E7%83%9F%E8%8A%B1%E5%A4%AA%E9%9C%87%E6%92%BC%E4%BA%86) | Pháo hoa Vạn Ninh Nhật Nguyệt Loan quá choáng ngợp | 774.2万 |
| 42 | 🔥 Trend/Khác | [2027跨年文案](https://www.douyin.com/search/2027%E8%B7%A8%E5%B9%B4%E6%96%87%E6%A1%88) | Văn án đêm giao thừa năm 2027 | 774.1万 |
| 43 | 💻 Công nghệ | [2026抖音年度必看AIGC精品](https://www.douyin.com/search/2026%E6%8A%96%E9%9F%B3%E5%B9%B4%E5%BA%A6%E5%BF%85%E7%9C%8BAIGC%E7%B2%BE%E5%93%81) | Tuyển chọn tác phẩm AIGC phải xem năm 2026 của Douyin | 773.7万 |
| 44 | 🔥 Trend/Khác | [潘晓婷一杆打进2027](https://www.douyin.com/search/%E6%BD%98%E6%99%93%E5%A9%B7%E4%B8%80%E6%9D%86%E6%89%93%E8%BF%9B2027) | Phan Hiểu Đình một cú đánh vào năm 2027 | 773.1万 |
| 45 | 🔥 Trend/Khác | [美顺长生打直球互说我爱你](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E9%95%BF%E7%94%9F%E6%89%93%E7%9B%B4%E7%90%83%E4%BA%92%E8%AF%B4%E6%88%91%E7%88%B1%E4%BD%A0) | Mỹ Thuận và Trường Sinh đánh thẳng nói yêu nhau | 772.8万 |
| 46 | 🔥 Trend/Khác | [美顺开始爱长生了](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E5%BC%80%E5%A7%8B%E7%88%B1%E9%95%BF%E7%94%9F%E4%BA%86) | Mỹ Thuận bắt đầu yêu Trường Sinh | 772.6万 |
| 47 | 🔥 Trend/Khác | [天下第一厨艺大会拼好综](https://www.douyin.com/search/%E5%A4%A9%E4%B8%8B%E7%AC%AC%E4%B8%80%E5%8E%A8%E8%89%BA%E5%A4%A7%E4%BC%9A%E6%8B%BC%E5%A5%BD%E7%BB%BC) | Đại hội đầu bếp số một thế giới ghép show hay | 772.5万 |
| 48 | 🔥 Trend/Khác | [秋冬古早韩系穿搭发力了](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%8F%A4%E6%97%A9%E9%9F%A9%E7%B3%BB%E7%A9%BF%E6%90%AD%E5%8F%91%E5%8A%9B%E4%BA%86) | Thời trang Hàn Quốc cổ điển thu đông phát huy | 772.4万 |
| 49 | 🔥 Trend/Khác | [声生不息第七期舞台好听](https://www.douyin.com/search/%E5%A3%B0%E7%94%9F%E4%B8%8D%E6%81%AF%E7%AC%AC%E4%B8%83%E6%9C%9F%E8%88%9E%E5%8F%B0%E5%A5%BD%E5%90%AC) | Sân khấu tập 7 của Âm Thanh Không Ngừng hay | 772.2万 |
| 50 | 🔥 Trend/Khác | [群星合唱我会等好有感觉](https://www.douyin.com/search/%E7%BE%A4%E6%98%9F%E5%90%88%E5%94%B1%E6%88%91%E4%BC%9A%E7%AD%89%E5%A5%BD%E6%9C%89%E6%84%9F%E8%A7%89) | Quần tinh hợp xướng Tôi Sẽ Đợi rất có cảm giác | 771.9万 |

## Độ hot cao nhất trong ngày

| # | Loại | Tin | Dịch | Độ hot |
|---:|---|---|---|---:|
| 1 | 🔥 Trend/Khác | [军人家属证正式启用](https://www.douyin.com/search/%E5%86%9B%E4%BA%BA%E5%AE%B6%E5%B1%9E%E8%AF%81%E6%AD%A3%E5%BC%8F%E5%90%AF%E7%94%A8) | Chính thức triển khai giấy chứng nhận thân nhân quân nhân | 1183.4万 |
| 2 | 🔥 Trend/Khác | [羊年当然要做小羊美甲](https://www.douyin.com/search/%E7%BE%8A%E5%B9%B4%E5%BD%93%E7%84%B6%E8%A6%81%E5%81%9A%E5%B0%8F%E7%BE%8A%E7%BE%8E%E7%94%B2) | Năm Dê tất nhiên phải làm móng tay hình cừu con | 1170.5万 |
| 3 | 🔥 Trend/Khác | [足迹2026](https://www.douyin.com/search/%E8%B6%B3%E8%BF%B92026) | Dấu chân 2026 | 1137.9万 |
| 4 | 🔥 Trend/Khác | [北京首钢95:78上海久事](https://www.douyin.com/search/%E5%8C%97%E4%BA%AC%E9%A6%96%E9%92%A295:78%E4%B8%8A%E6%B5%B7%E4%B9%85%E4%BA%8B) | Bắc Kinh Shougang 95:78 Thượng Hải Jiushi | 1136.9万 |
| 5 | 🔥 Trend/Khác | [2027年的第一条祝福](https://www.douyin.com/search/2027%E5%B9%B4%E7%9A%84%E7%AC%AC%E4%B8%80%E6%9D%A1%E7%A5%9D%E7%A6%8F) | Lời chúc đầu tiên năm 2027 | 1073.2万 |
| 6 | 🔥 Trend/Khác | [恭喜你刷到我2027第一条抖音](https://www.douyin.com/search/%E6%81%AD%E5%96%9C%E4%BD%A0%E5%88%B7%E5%88%B0%E6%88%912027%E7%AC%AC%E4%B8%80%E6%9D%A1%E6%8A%96%E9%9F%B3) | Chúc mừng bạn đã lướt đến Douyin đầu tiên năm 2027 của tôi | 1066.1万 |
| 7 | 🔥 Trend/Khác | [2027向好吃的方向发展](https://www.douyin.com/search/2027%E5%90%91%E5%A5%BD%E5%90%83%E7%9A%84%E6%96%B9%E5%90%91%E5%8F%91%E5%B1%95) | Năm 2027 phát triển theo hướng đồ ăn ngon | 950.3万 |
| 8 | 🔥 Trend/Khác | [有缘无份 这结局我认](https://www.douyin.com/search/%E6%9C%89%E7%BC%98%E6%97%A0%E4%BB%BD%20%E8%BF%99%E7%BB%93%E5%B1%80%E6%88%91%E8%AE%A4) | Có duyên không phận, kết cục này tôi nhận | 944.5万 |
| 9 | 🔥 Trend/Khác | [写给你的新年信](https://www.douyin.com/search/%E5%86%99%E7%BB%99%E4%BD%A0%E7%9A%84%E6%96%B0%E5%B9%B4%E4%BF%A1) | Lá thư năm mới viết cho bạn | 943.8万 |
| 10 | 🔥 Trend/Khác | [地球村的不扫兴接力跨年](https://www.douyin.com/search/%E5%9C%B0%E7%90%83%E6%9D%91%E7%9A%84%E4%B8%8D%E6%89%AB%E5%85%B4%E6%8E%A5%E5%8A%9B%E8%B7%A8%E5%B9%B4) | Lễ chuyền tay không nhạt nhòa đón năm mới toàn cầu | 943.3万 |
| 11 | 🔥 Trend/Khác | [新年启新程 开篇先清朗](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E5%90%AF%E6%96%B0%E7%A8%8B%20%E5%BC%80%E7%AF%87%E5%85%88%E6%B8%85%E6%9C%97) | Năm mới khởi hành mới, mở đầu trong sáng | 942.2万 |
| 12 | 🔥 Trend/Khác | [交换新年旅行愿望清单](https://www.douyin.com/search/%E4%BA%A4%E6%8D%A2%E6%96%B0%E5%B9%B4%E6%97%85%E8%A1%8C%E6%84%BF%E6%9C%9B%E6%B8%85%E5%8D%95) | Trao đổi danh sách nguyện vọng du lịch năm mới | 942万 |
| 13 | 🔥 Trend/Khác | [隐瞒之事大结局](https://www.douyin.com/search/%E9%9A%90%E7%9E%92%E4%B9%8B%E4%BA%8B%E5%A4%A7%E7%BB%93%E5%B1%80) | Đại kết cục của Những Điều Che Giấu | 939.3万 |
| 14 | 🔥 Trend/Khác | [我们生活在南京挺好看的](https://www.douyin.com/search/%E6%88%91%E4%BB%AC%E7%94%9F%E6%B4%BB%E5%9C%A8%E5%8D%97%E4%BA%AC%E6%8C%BA%E5%A5%BD%E7%9C%8B%E7%9A%84) | Chúng tôi sống ở Nam Kinh thật hay | 936.2万 |
| 15 | 🔥 Trend/Khác | [时间在倒数你在左右](https://www.douyin.com/search/%E6%97%B6%E9%97%B4%E5%9C%A8%E5%80%92%E6%95%B0%E4%BD%A0%E5%9C%A8%E5%B7%A6%E5%8F%B3) | Thời gian đang đếm ngược, bạn ở bên trái phải | 933.6万 |
| 16 | 🔥 Trend/Khác | [新年给大家跳一个Good News](https://www.douyin.com/search/%E6%96%B0%E5%B9%B4%E7%BB%99%E5%A4%A7%E5%AE%B6%E8%B7%B3%E4%B8%80%E4%B8%AAGood%20News) | Năm mới nhảy tặng mọi người một điệu Good News | 921.5万 |
| 17 | 💻 Công nghệ | [安徽卫视跨年全员AI](https://www.douyin.com/search/%E5%AE%89%E5%BE%BD%E5%8D%AB%E8%A7%86%E8%B7%A8%E5%B9%B4%E5%85%A8%E5%91%98AI) | Đài An Huy đêm giao thừa toàn bộ AI | 920.3万 |
| 18 | 📰 Thời sự | [法院裁定恒大地产集团破产](https://www.douyin.com/search/%E6%B3%95%E9%99%A2%E8%A3%81%E5%AE%9A%E6%81%92%E5%A4%A7%E5%9C%B0%E4%BA%A7%E9%9B%86%E5%9B%A2%E7%A0%B4%E4%BA%A7) | Tòa án phán quyết Tập đoàn Bất động sản Hằng Đại phá sản | 917.6万 |
| 19 | 🔥 Trend/Khác | [哈尔滨跨年烟花下的万人合唱](https://www.douyin.com/search/%E5%93%88%E5%B0%94%E6%BB%A8%E8%B7%A8%E5%B9%B4%E7%83%9F%E8%8A%B1%E4%B8%8B%E7%9A%84%E4%B8%87%E4%BA%BA%E5%90%88%E5%94%B1) | Hát đồng ca dưới pháo hoa đêm giao thừa Cáp Nhĩ Tân | 916.6万 |
| 20 | 🔥 Trend/Khác | [全员进入紧身牛仔裤时代](https://www.douyin.com/search/%E5%85%A8%E5%91%98%E8%BF%9B%E5%85%A5%E7%B4%A7%E8%BA%AB%E7%89%9B%E4%BB%94%E8%A3%A4%E6%97%B6%E4%BB%A3) | Toàn bộ bước vào thời đại quần jeans bó | 914.3万 |
| 21 | 🔥 Trend/Khác | [百young非遗展闪现泉州](https://www.douyin.com/search/%E7%99%BEyoung%E9%9D%9E%E9%81%97%E5%B1%95%E9%97%AA%E7%8E%B0%E6%B3%89%E5%B7%9E) | Triển lãm di sản phi vật thể trăm young lóe sáng Tuyền Châu | 913.2万 |
| 22 | 🔥 Trend/Khác | [2027年第一场升旗仪式](https://www.douyin.com/search/2027%E5%B9%B4%E7%AC%AC%E4%B8%80%E5%9C%BA%E5%8D%87%E6%97%97%E4%BB%AA%E5%BC%8F) | Lễ chào cờ đầu tiên năm 2027 | 912.9万 |
| 23 | 🔥 Trend/Khác | [张泉灵对话天蚕土豆](https://www.douyin.com/search/%E5%BC%A0%E6%B3%89%E7%81%B5%E5%AF%B9%E8%AF%9D%E5%A4%A9%E8%9A%95%E5%9C%9F%E8%B1%86) | Trương Tuyền Linh trò chuyện với Thiên Tằm Thổ Đậu | 912.7万 |
| 24 | 🔥 Trend/Khác | [王钰栋先租后买加盟中日德兰](https://www.douyin.com/search/%E7%8E%8B%E9%92%B0%E6%A0%8B%E5%85%88%E7%A7%9F%E5%90%8E%E4%B9%B0%E5%8A%A0%E7%9B%9F%E4%B8%AD%E6%97%A5%E5%BE%B7%E5%85%B0) | Vương Ngọc Đống cho mượn trước mua sau gia nhập Midtjylland | 911.8万 |
| 25 | 🔥 Trend/Khác | [蔡徐坤2027神图首发](https://www.douyin.com/search/%E8%94%A1%E5%BE%90%E5%9D%A42027%E7%A5%9E%E5%9B%BE%E9%A6%96%E5%8F%91) | Thần đồ 2027 của Thái Từ Khôn ra mắt | 908.1万 |
| 26 | 🎬 Giải trí | [陈奕迅空降刘德华香港演唱会](https://www.douyin.com/search/%E9%99%88%E5%A5%95%E8%BF%85%E7%A9%BA%E9%99%8D%E5%88%98%E5%BE%B7%E5%8D%8E%E9%A6%99%E6%B8%AF%E6%BC%94%E5%94%B1%E4%BC%9A) | Trần Dịch Tấn bất ngờ xuất hiện tại concert Hồng Kông của Lưu Đức Hoa | 904.7万 |
| 27 | 🔥 Trend/Khác | [2027年元旦祝福语](https://www.douyin.com/search/2027%E5%B9%B4%E5%85%83%E6%97%A6%E7%A5%9D%E7%A6%8F%E8%AF%AD) | Lời chúc Tết Dương lịch năm 2027 | 857.6万 |
| 28 | 🔥 Trend/Khác | [今天没作业笑了就作废](https://www.douyin.com/search/%E4%BB%8A%E5%A4%A9%E6%B2%A1%E4%BD%9C%E4%B8%9A%E7%AC%91%E4%BA%86%E5%B0%B1%E4%BD%9C%E5%BA%9F) | Hôm nay không có bài tập, cười là bài tập vô hiệu | 833.7万 |
| 29 | 🔥 Trend/Khác | [赵露思的年终总结](https://www.douyin.com/search/%E8%B5%B5%E9%9C%B2%E6%80%9D%E7%9A%84%E5%B9%B4%E7%BB%88%E6%80%BB%E7%BB%93) | Tổng kết cuối năm của Triệu Lộ Tư | 827.4万 |
| 30 | 🔥 Trend/Khác | [美顺与长生回娘家有年味了](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E4%B8%8E%E9%95%BF%E7%94%9F%E5%9B%9E%E5%A8%98%E5%AE%B6%E6%9C%89%E5%B9%B4%E5%91%B3%E4%BA%86) | Mỹ Thuận và Trường Sinh về nhà mẹ đẻ có không khí Tết | 822.1万 |
| 31 | 🔥 Trend/Khác | [迪丽热巴2027神图首发](https://www.douyin.com/search/%E8%BF%AA%E4%B8%BD%E7%83%AD%E5%B7%B42027%E7%A5%9E%E5%9B%BE%E9%A6%96%E5%8F%91) | Thần đồ 2027 của Địch Lệ Nhiệt Ba ra mắt | 800.9万 |
| 32 | 🎬 Giải trí | [电影活久久后劲好大](https://www.douyin.com/search/%E7%94%B5%E5%BD%B1%E6%B4%BB%E4%B9%85%E4%B9%85%E5%90%8E%E5%8A%B2%E5%A5%BD%E5%A4%A7) | Phim Sống Lâu Lâu hậu vị rất mạnh | 800.7万 |
| 33 | 🔥 Trend/Khác | [青稚祝你2027事事如愿](https://www.douyin.com/search/%E9%9D%92%E7%A8%9A%E7%A5%9D%E4%BD%A02027%E4%BA%8B%E4%BA%8B%E5%A6%82%E6%84%BF) | Thanh Trĩ chúc bạn năm 2027 mọi sự như ý | 782.4万 |
| 34 | 🔥 Trend/Khác | [火旺李志请神嘞名场面](https://www.douyin.com/search/%E7%81%AB%E6%97%BA%E6%9D%8E%E5%BF%97%E8%AF%B7%E7%A5%9E%E5%98%9E%E5%90%8D%E5%9C%BA%E9%9D%A2) | Cảnh thần thánh Hỏa Vượng Lý Chí mời thần | 778.8万 |
| 35 | 🔥 Trend/Khác | [王源逗我新年第一笑](https://www.douyin.com/search/%E7%8E%8B%E6%BA%90%E9%80%97%E6%88%91%E6%96%B0%E5%B9%B4%E7%AC%AC%E4%B8%80%E7%AC%91) | Vương Nguyên chọc tôi cười đầu năm | 778.8万 |
| 36 | 🔥 Trend/Khác | [和石昊一起切大号迎新年](https://www.douyin.com/search/%E5%92%8C%E7%9F%B3%E6%98%8A%E4%B8%80%E8%B5%B7%E5%88%87%E5%A4%A7%E5%8F%B7%E8%BF%8E%E6%96%B0%E5%B9%B4) | Cùng Thạch Hạo cắt đại hào đón năm mới | 778.1万 |
| 37 | 🔥 Trend/Khác | [贝儿颜人中跨年合唱](https://www.douyin.com/search/%E8%B4%9D%E5%84%BF%E9%A2%9C%E4%BA%BA%E4%B8%AD%E8%B7%A8%E5%B9%B4%E5%90%88%E5%94%B1) | Belle và Yan Renzhong hát hợp xướng đêm giao thừa | 775.3万 |
| 38 | 🎮 Game/Anime | [火影手游百战忍者限时返场](https://www.douyin.com/search/%E7%81%AB%E5%BD%B1%E6%89%8B%E6%B8%B8%E7%99%BE%E6%88%98%E5%BF%8D%E8%80%85%E9%99%90%E6%97%B6%E8%BF%94%E5%9C%BA) | Ninja bách chiến trong game Naruto Mobile trở lại giới hạn thời gian | 775.1万 |
| 39 | 🔥 Trend/Khác | [哈利法塔烟花秀堪称一绝](https://www.douyin.com/search/%E5%93%88%E5%88%A9%E6%B3%95%E5%A1%94%E7%83%9F%E8%8A%B1%E7%A7%80%E5%A0%AA%E7%A7%B0%E4%B8%80%E7%BB%9D) | Màn pháo hoa Burj Khalifa được ca ngợi tuyệt đỉnh | 774.4万 |
| 40 | 🔥 Trend/Khác | [第五人格就这样跨进2027](https://www.douyin.com/search/%E7%AC%AC%E4%BA%94%E4%BA%BA%E6%A0%BC%E5%B0%B1%E8%BF%99%E6%A0%B7%E8%B7%A8%E8%BF%9B2027) | Identity V cứ thế bước vào năm 2027 | 774.3万 |
| 41 | 🔥 Trend/Khác | [万宁日月湾烟花太震撼了](https://www.douyin.com/search/%E4%B8%87%E5%AE%81%E6%97%A5%E6%9C%88%E6%B9%BE%E7%83%9F%E8%8A%B1%E5%A4%AA%E9%9C%87%E6%92%BC%E4%BA%86) | Pháo hoa Vạn Ninh Nhật Nguyệt Loan quá choáng ngợp | 774.2万 |
| 42 | 🔥 Trend/Khác | [2027跨年文案](https://www.douyin.com/search/2027%E8%B7%A8%E5%B9%B4%E6%96%87%E6%A1%88) | Văn án đêm giao thừa năm 2027 | 774.1万 |
| 43 | 💻 Công nghệ | [2026抖音年度必看AIGC精品](https://www.douyin.com/search/2026%E6%8A%96%E9%9F%B3%E5%B9%B4%E5%BA%A6%E5%BF%85%E7%9C%8BAIGC%E7%B2%BE%E5%93%81) | Tuyển chọn tác phẩm AIGC phải xem năm 2026 của Douyin | 773.7万 |
| 44 | 🔥 Trend/Khác | [潘晓婷一杆打进2027](https://www.douyin.com/search/%E6%BD%98%E6%99%93%E5%A9%B7%E4%B8%80%E6%9D%86%E6%89%93%E8%BF%9B2027) | Phan Hiểu Đình một cú đánh vào năm 2027 | 773.1万 |
| 45 | 🔥 Trend/Khác | [美顺长生打直球互说我爱你](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E9%95%BF%E7%94%9F%E6%89%93%E7%9B%B4%E7%90%83%E4%BA%92%E8%AF%B4%E6%88%91%E7%88%B1%E4%BD%A0) | Mỹ Thuận và Trường Sinh đánh thẳng nói yêu nhau | 772.8万 |
| 46 | 🔥 Trend/Khác | [美顺开始爱长生了](https://www.douyin.com/search/%E7%BE%8E%E9%A1%BA%E5%BC%80%E5%A7%8B%E7%88%B1%E9%95%BF%E7%94%9F%E4%BA%86) | Mỹ Thuận bắt đầu yêu Trường Sinh | 772.6万 |
| 47 | 🔥 Trend/Khác | [天下第一厨艺大会拼好综](https://www.douyin.com/search/%E5%A4%A9%E4%B8%8B%E7%AC%AC%E4%B8%80%E5%8E%A8%E8%89%BA%E5%A4%A7%E4%BC%9A%E6%8B%BC%E5%A5%BD%E7%BB%BC) | Đại hội đầu bếp số một thế giới ghép show hay | 772.5万 |
| 48 | 🔥 Trend/Khác | [秋冬古早韩系穿搭发力了](https://www.douyin.com/search/%E7%A7%8B%E5%86%AC%E5%8F%A4%E6%97%A9%E9%9F%A9%E7%B3%BB%E7%A9%BF%E6%90%AD%E5%8F%91%E5%8A%9B%E4%BA%86) | Thời trang Hàn Quốc cổ điển thu đông phát huy | 772.4万 |
| 49 | 🔥 Trend/Khác | [声生不息第七期舞台好听](https://www.douyin.com/search/%E5%A3%B0%E7%94%9F%E4%B8%8D%E6%81%AF%E7%AC%AC%E4%B8%83%E6%9C%9F%E8%88%9E%E5%8F%B0%E5%A5%BD%E5%90%AC) | Sân khấu tập 7 của Âm Thanh Không Ngừng hay | 772.2万 |
| 50 | 🔥 Trend/Khác | [群星合唱我会等好有感觉](https://www.douyin.com/search/%E7%BE%A4%E6%98%9F%E5%90%88%E5%94%B1%E6%88%91%E4%BC%9A%E7%AD%89%E5%A5%BD%E6%9C%89%E6%84%9F%E8%A7%89) | Quần tinh hợp xướng Tôi Sẽ Đợi rất có cảm giác | 771.9万 |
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
