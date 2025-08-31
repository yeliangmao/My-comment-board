package pkg

import (
	"Gin/srv/comment"
	"bytes"

	"github.com/tealeg/xlsx"
)

func ExportToXLSX(data []*comment.CommentData, buffer *bytes.Buffer) error {
	// 创建新的xlsx文件
	file := xlsx.NewFile()

	// 添加工作表
	sheet, err := file.AddSheet("人员信息")
	if err != nil {
		return err
	}

	// 添加表头行
	headerRow := sheet.AddRow()
	headerRow.AddCell().SetValue("发布时间")
	headerRow.AddCell().SetValue("评论ID")
	headerRow.AddCell().SetValue("评论父级id")
	headerRow.AddCell().SetValue("评论内容")

	// 设置表头样式
	for _, cell := range headerRow.Cells {
		cell.SetStyle(getHeaderStyle())
	}

	// 添加数据行
	for _, person := range data {
		row := sheet.AddRow()
		row.AddCell().SetValue(person.CreatedAt)
		row.AddCell().SetValue(person.Id)
		row.AddCell().SetValue(person.Depth)
		row.AddCell().SetValue(person.Data)
	}

	// 自动调整列宽
	for i := 0; i < len(headerRow.Cells); i++ {
		sheet.SetColWidth(i, i, 20)
	}

	// 保存文件
	return file.Write(buffer)
}

// 获取表头样式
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
