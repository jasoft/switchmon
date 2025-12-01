APP := switchmon

.PHONY: build build_classic run clean package install_app

build:
	CGO_LDFLAGS="-Wl,-no_warn_duplicate_libraries" go build -o $(APP)

build_classic:
	CGO_LDFLAGS="-Wl,-ld_classic" go build -o $(APP)

run:
	CGO_LDFLAGS="-Wl,-no_warn_duplicate_libraries" go run .

clean:
	rm -f $(APP)

package:
	@FYNE_BIN=$$(command -v fyne || echo "$$HOME/go/bin/fyne"); \
	if [ ! -x "$$FYNE_BIN" ]; then echo "Error: 未找到 fyne CLI，请确认已安装并将 $$HOME/go/bin 加入 PATH" && exit 1; fi; \
	"$$FYNE_BIN" package -name SwitchMon --app-id com.switchmon.app --release --icon /Users/weiwang/Projects/switchmon/assets/icon.png

install_app:
	@[ -d "SwitchMon.app" ] || (echo "Error: 未找到 SwitchMon.app，请先执行 make package" && exit 1)
	cp -R SwitchMon.app /Applications/
