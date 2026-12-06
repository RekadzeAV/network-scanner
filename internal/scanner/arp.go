package scanner

// ARP-функции вынесены из scanner.go в отдельный файл (B2, декомпозиция).
// Пакет прежний (scanner), сигнатуры и поведение не изменены — это чистый
// перенос, снижающий размер scanner.go и риск регрессий при будущих правках.

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"

	"network-scanner/internal/platform"
)

// getMACAddress получает MAC адрес через ARP
func (ns *NetworkScanner) getMACAddress(ip net.IP) (string, error) {
	if ip == nil || ip.To4() == nil {
		return "", fmt.Errorf("MAC адрес через ARP доступен только для IPv4")
	}

	if ns.networkProber != nil {
		if hwAddr, err := ns.networkProber.ResolveMAC(ip.String()); err == nil && hwAddr != nil {
			return hwAddr.String(), nil
		}
	}

	// Сначала пытаемся прочитать из ARP таблицы системы (если доступно)
	mac, err := ns.readMACFromARPTable(ip)
	if err == nil {
		return mac, nil
	}

	// Если не получилось, пытаемся отправить ARP запрос через pcap
	// Это требует root прав на некоторых системах
	return ns.getMACViaARPRequest(ip)
}

// readMACFromARPTable читает MAC из системной ARP таблицы
func (ns *NetworkScanner) readMACFromARPTable(ip net.IP) (string, error) {
	ipStr := ip.String()

	switch runtime.GOOS {
	case "linux":
		return ns.readMACFromLinuxARP(ipStr)
	case "windows":
		return ns.readMACFromWindowsARP(ipStr)
	case "darwin":
		return ns.readMACFromDarwinARP(ipStr)
	default:
		return "", fmt.Errorf("платформа %s не поддерживается", runtime.GOOS)
	}
}

// readMACFromLinuxARP читает MAC адрес из /proc/net/arp на Linux
func (ns *NetworkScanner) readMACFromLinuxARP(ipStr string) (string, error) {
	file, err := os.Open("/proc/net/arp")
	if err != nil {
		return "", fmt.Errorf("не удалось открыть /proc/net/arp: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// Пропускаем заголовок
	if scanner.Scan() {
		_ = scanner.Text()
	}

	var lines []string
	for scanner.Scan() {
		// Проверяем контекст для возможности отмены
		select {
		case <-ns.ctx.Done():
			return "", fmt.Errorf("сканирование отменено")
		default:
		}

		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("ошибка чтения /proc/net/arp: %v", err)
	}

	if mac, ok := parseLinuxARPOutput(ipStr, lines); ok {
		return mac, nil
	}

	return "", fmt.Errorf("MAC адрес для %s не найден в ARP таблице", ipStr)
}

// parseLinuxARPOutput разбирает строки /proc/net/arp и возвращает MAC для ipStr.
//
// Формат строки: IP address HW type Flags HW address Mask Device
// То есть fields[0] = IP, fields[3] = HW address (MAC).
// Возвращает (mac, true), если найдена валидная запись.
func parseLinuxARPOutput(ipStr string, lines []string) (string, bool) {
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		if fields[0] != ipStr {
			continue
		}
		mac := fields[3]
		if mac != "00:00:00:00:00:00" && mac != "<incomplete>" {
			return mac, true
		}
	}
	return "", false
}

// readMACFromWindowsARP читает MAC адрес через команду arp -a на Windows
func (ns *NetworkScanner) readMACFromWindowsARP(ipStr string) (string, error) {
	// Создаем контекст с таймаутом для избежания зависания в Windows
	ctx, cancel := context.WithTimeout(ns.ctx, arpCommandTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "arp", "-a", ipStr)
	platform.HideWindow(cmd)
	output, err := cmd.Output()
	if err != nil {
		// Проверяем, не был ли это таймаут
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("таймаут выполнения arp -a")
		}
		return "", fmt.Errorf("ошибка выполнения arp -a: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		// Формат Windows: "  192.168.1.1          00-11-22-33-44-55     dynamic"
		// Ищем строку с нужным IP
		if strings.Contains(line, ipStr) {
			fields := strings.Fields(line)
			for i, field := range fields {
				// Ищем поле, которое выглядит как MAC адрес (XX-XX-XX-XX-XX-XX)
				if strings.Contains(field, "-") && len(field) == 17 {
					// Конвертируем формат Windows (XX-XX-XX-XX-XX-XX) в стандартный (XX:XX:XX:XX:XX:XX)
					mac := strings.ReplaceAll(field, "-", ":")
					// Проверяем, что это не пустой MAC
					if mac != "00:00:00:00:00:00" {
						return mac, nil
					}
				}
				// Также проверяем формат с двоеточиями
				if strings.Contains(field, ":") && len(field) == 17 && i > 0 {
					// Проверяем, что предыдущее поле - это IP
					if i > 0 && fields[i-1] == ipStr {
						if field != "00:00:00:00:00:00" {
							return field, nil
						}
					}
				}
			}
		}
	}

	return "", fmt.Errorf("MAC адрес для %s не найден в ARP таблице", ipStr)
}

// readMACFromDarwinARP читает MAC адрес через команду arp -a на macOS
func (ns *NetworkScanner) readMACFromDarwinARP(ipStr string) (string, error) {
	// Создаем контекст с таймаутом
	ctx, cancel := context.WithTimeout(ns.ctx, arpCommandTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "arp", "-n", ipStr)
	platform.HideWindow(cmd)
	output, err := cmd.Output()
	if err != nil {
		// Проверяем, не был ли это таймаут
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("таймаут выполнения arp -n")
		}
		return "", fmt.Errorf("ошибка выполнения arp -n: %v", err)
	}

	// Формат macOS: "? (192.168.1.1) at aa:bb:cc:dd:ee:ff on en0 ifscope [ethernet]"
	// или просто: "192.168.1.1 (192.168.1.1) at aa:bb:cc:dd:ee:ff on en0"
	if mac, ok := parseDarwinARPLine(string(output)); ok {
		return mac, nil
	}

	// Альтернативный способ: парсим весь вывод arp -a
	cmd = exec.CommandContext(ctx, "arp", "-a")
	platform.HideWindow(cmd)
	output, err = cmd.Output()
	if err != nil {
		// Проверяем, не был ли это таймаут
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("таймаут выполнения arp -a")
		}
		return "", fmt.Errorf("ошибка выполнения arp -a: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, ipStr) {
			if mac, ok := parseDarwinARPLine(line); ok {
				return mac, nil
			}
		}
	}

	return "", fmt.Errorf("MAC адрес для %s не найден в ARP таблице", ipStr)
}

// parseDarwinARPLine извлекает MAC из строки вывода `arp` в формате macOS.
//
// Ожидаемый формат: "<host> (<ip>) at aa:bb:cc:dd:ee:ff on en0 ...".
// Возвращает (mac, true), если найдено валидное значение после "at ".
// Нулевой MAC и маркер "(incomplete)" считаются отсутствием записи.
func parseDarwinARPLine(line string) (string, bool) {
	if !strings.Contains(line, "at ") {
		return "", false
	}
	parts := strings.Split(line, "at ")
	if len(parts) <= 1 {
		return "", false
	}
	fields := strings.Fields(parts[1])
	if len(fields) == 0 {
		return "", false
	}
	macPart := fields[0]
	if !strings.Contains(macPart, ":") || len(macPart) != 17 {
		return "", false
	}
	if macPart == "00:00:00:00:00:00" || macPart == "(incomplete)" {
		return "", false
	}
	return macPart, true
}

// getMACViaARPRequest отправляет ARP запрос для получения MAC
func (ns *NetworkScanner) getMACViaARPRequest(ip net.IP) (string, error) {
	// Получаем интерфейсы с таймаутом (избегаем зависания в Windows)
	interfacesChan := make(chan []net.Interface, 1)
	errChan := make(chan error, 1)
	go func() {
		interfaces, err := net.Interfaces()
		if err != nil {
			errChan <- err
			return
		}
		interfacesChan <- interfaces
	}()

	var interfaces []net.Interface
	select {
	case interfaces = <-interfacesChan:
		// Успешно получили интерфейсы
	case err := <-errChan:
		return "", err
	case <-time.After(ifaceTimeout):
		return "", fmt.Errorf("таймаут получения сетевых интерфейсов")
	case <-ns.ctx.Done():
		return "", fmt.Errorf("сканирование отменено")
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		// Получаем IP интерфейса с таймаутом (избегаем зависания в Windows)
		addrsChan := make(chan []net.Addr, 1)
		addrErrChan := make(chan error, 1)
		go func() {
			addrs, err := iface.Addrs()
			if err != nil {
				addrErrChan <- err
				return
			}
			addrsChan <- addrs
		}()

		var addrs []net.Addr
		select {
		case addrs = <-addrsChan:
			// Успешно получили адреса
		case err := <-addrErrChan:
			_ = err
			continue
		case <-time.After(ifaceAddrTimeout):
			// Таймаут для получения адресов интерфейса, пропускаем этот интерфейс
			continue
		case <-ns.ctx.Done():
			return "", fmt.Errorf("сканирование отменено")
		}

		var localIP net.IP
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				localIP = ipnet.IP
				break
			}
		}

		if localIP == nil {
			continue
		}

		// Пытаемся открыть интерфейс (может требовать root прав)
		handle, err := openLivePcap(iface.Name, pcapBufferSize, true)
		if err != nil {
			// Если не получилось (нет прав), пропускаем
			continue
		}
		defer handle.Close()

		// Создаем ARP запрос
		eth := layers.Ethernet{
			SrcMAC:       iface.HardwareAddr,
			DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
			EthernetType: layers.EthernetTypeARP,
		}

		arp := layers.ARP{
			AddrType:          layers.LinkTypeEthernet,
			Protocol:          layers.EthernetTypeIPv4,
			HwAddressSize:     6,
			ProtAddressSize:   4,
			Operation:         layers.ARPRequest,
			SourceHwAddress:   []byte(iface.HardwareAddr),
			SourceProtAddress: []byte(localIP.To4()),
			DstHwAddress:      []byte{0, 0, 0, 0, 0, 0},
			DstProtAddress:    []byte(ip.To4()),
		}

		buf := gopacket.NewSerializeBuffer()
		opts := gopacket.SerializeOptions{}
		if err := gopacket.SerializeLayers(buf, opts, &eth, &arp); err != nil {
			continue
		}

		// Отправляем пакет
		if err := handle.WritePacketData(buf.Bytes()); err != nil {
			continue
		}

		// Ждем ответ
		packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
		timeout := time.After(arpResponseTimeout)
		for {
			select {
			case packet := <-packetSource.Packets():
				arpLayer := packet.Layer(layers.LayerTypeARP)
				if arpLayer != nil {
					arpResp, _ := arpLayer.(*layers.ARP)
					if arpResp != nil && arpResp.Operation == layers.ARPReply {
						srcIP := net.IP(arpResp.SourceProtAddress)
						if srcIP.Equal(ip) {
							return net.HardwareAddr(arpResp.SourceHwAddress).String(), nil
						}
					}
				}
			case <-timeout:
				return "", fmt.Errorf("таймаут ARP запроса")
			case <-ns.ctx.Done():
				return "", fmt.Errorf("сканирование отменено")
			}
		}
	}

	return "", fmt.Errorf("MAC адрес не найден")
}
