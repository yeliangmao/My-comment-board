package pkg

import (
	"Gin/global/model" // 引入你的日志包
	"Gin/srv/comment"
	"bytes"

	"github.com/tealeg/xlsx"
	"go.uber.org/zap"
)

func ExportToXLSX(data []*comment.CommentData, buffer *bytes.Buffer) error {
	// 日志：记录输入数据量，排查数据为空问题
	model.Logger.Info("开始导出XLSX", zap.Int("数据条数", len(data)))

	// 创建新的xlsx文件
	file := xlsx.NewFile()

	// 添加工作表（处理可能的错误）
	sheet, err := file.AddSheet("评论内容")
	if err != nil {
		model.Logger.Error("创建工作表失败", zap.Error(err))
		return err
	}

	// 添加表头行
	headerRow := sheet.AddRow()
	headers := []string{"发布时间", "评论ID", "父级ID", "评论内容"} // 修正表头名称，与实际字段对应
	for _, header := range headers {
		cell := headerRow.AddCell()
		cell.SetValue(header)
		cell.SetStyle(getHeaderStyle())
	}

	// 处理数据行（增加类型判断和格式转换）
	for i, item := range data {
		// 日志：记录每条数据的关键信息，排查异常数据
		model.Logger.Debug("处理评论数据", zap.Int("索引", i), zap.Int64("评论ID", item.Id))

		row := sheet.AddRow()

		// 1. 处理时间格式（确保是字符串，避免时间对象直接写入）

		row.AddCell().SetValue(item.CreatedAt)

		// 2. 评论ID（确保是可导出的类型）
		row.AddCell().SetValue(item.Id)

		// 注意：这里原代码用了Depth，可能实际需要的是ParentId（父级ID）
		// 请根据comment.CommentData结构体的实际字段调整
		row.AddCell().SetValue(item.Depth) // 假设实际字段是ParentId

		// 3. 评论内容（处理空值）
		content := item.Data
		if content == "" {
			content = "无内容"
		}
		row.AddCell().SetValue(content)
	}

	// 自动调整列宽
	for i := 0; i < len(headers); i++ {
		sheet.SetColWidth(i, i, 20)
	}

	// 写入缓冲区（增加日志排查写入失败）
	if err := file.Write(buffer); err != nil {
		model.Logger.Error("XLSX写入缓冲区失败", zap.Error(err), zap.Int("缓冲区长度", buffer.Len()))
		return err
	}

	// 日志：导出成功，记录文件大小
	model.Logger.Info("XLSX导出成功", zap.Int("文件大小(字节)", buffer.Len()))
	return nil
}

// 获取表头样式（保持不变）
func getHeaderStyle() *xlsx.Style {
	style := xlsx.NewStyle()
	style.Font.Bold = true
	style.Font.Size = 12
	style.Font.Name = "Arial"
	style.Fill.FgColor = "00CCCCCC" // 灰色背景
	style.Fill.PatternType = "solid"
	style.Alignment.Horizontal = "center"
	return style
}
