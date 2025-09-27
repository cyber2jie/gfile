# gfile
go实现的文件操作工具，可快速完成匹配文件的复制，删除等操作。


## 使用  

```  
Usage:
  gfile <dir> [flags]

Flags:
  -h, --help             help for gfile
  -m, --match string     match regex pattern
  -o, --operate string   operate type[delete|copy|list]
  -s, --safe             safe mode (default true)

删除dir1下所有子目录下.git目录  
gfile dir1 -m ^.git$  -o delete -s=false  

```  
