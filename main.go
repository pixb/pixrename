package main

import (
	"crypto/rand"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/barasher/go-exiftool"
	"github.com/spf13/cobra"
)

var Version = "development" // 由构建时注入

var rootCmd = &cobra.Command{
	Use:   "pixrename",
	Short: "rename file.",
	Long:  fmt.Sprintf("rename file.\nVersion: %s", Version),
	Run: func(cmd *cobra.Command, args []string) {
		path, err := cmd.Flags().GetString("path")
		cobra.CheckErr(err)
		path, err = filepath.Abs(path)
		cobra.CheckErr(err)
		// check path exists
		_, err = os.Stat(path)
		cobra.CheckErr(err)
		fmt.Printf("rename %s path files.\n", path)
		// Walk path‘s all files.
		filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			pathTime := time.Now()
			info, err := d.Info()
			if err != nil {
				pathTime = info.ModTime()
			}
			exifTime := getExifCreateDate(path)
			if exifTime != nil {
				pathTime = *exifTime
			}
			fmt.Printf("file: %s\t time: %v\n", path, pathTime)
			timeStr := pathTime.Format("2006-01-02-15-04-05")
			fmt.Println("timeStr:", timeStr)
			// 生成5位随机字符
			randStr := make([]byte, 5)
			rand.Read(randStr)
			for i := range randStr {
				randStr[i] = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"[randStr[i]%62]
			}
			fmt.Println("randStr:", string(randStr))
			fileName := fmt.Sprintf("%s-%s%s", timeStr, randStr, filepath.Ext(path))
			// rename
			newFilePath := filepath.Join(filepath.Dir(path), fileName)
			fmt.Println(newFilePath)
			err = os.Rename(path, newFilePath)
			if err != nil {
				return err
			}
			return nil
		})
	},
}

func getExifCreateDate(path string) *time.Time {
	et, err := exiftool.NewExiftool()
	if err != nil {
		return nil
	}
	defer et.Close()

	fileInfos := et.ExtractMetadata(path)
	for _, fileInfo := range fileInfos {
		if fileInfo.Err != nil {
			fmt.Printf("Error concerning %v: %v\n", fileInfo.File, fileInfo.Err)
			continue
		}

		for k, v := range fileInfo.Fields {
			// fmt.Printf("[%v] %v\n", k, v)
			if k == "CreateDate" {
				location, err := time.LoadLocation("Asia/Shanghai")
				if err != nil {
					return nil
				}
				inLocation, err := time.ParseInLocation("2006:01:02 15:04:05", v.(string), location)
				if err != nil {
					return nil
				}
				return &inLocation
			}
		}
		return nil
	}
	return nil
}

func init() {
	rootCmd.Flags().StringP("path", "p", "", "path of rename file.")
	rootCmd.MarkFlagRequired("path")
	
	rootCmd.PersistentFlags().BoolP("version", "v", false, "Print the version number")
	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		if v, _ := cmd.Flags().GetBool("version"); v {
			fmt.Println("pixrename version:", Version)
			os.Exit(0)
		}
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		cobra.CheckErr(err)
	}
}
