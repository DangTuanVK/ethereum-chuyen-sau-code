"""Chèn bảng lệnh vào chapters/phuluc-d/main.tex (giữa %%BANG và %%HETBANG) từ code/phuluc/ket-qua/lenh.tsv (đầu ra của code/phuluc/lenh)."""
import re
MO_TA = {
 'STOP':'Dừng, không trả dữ liệu','ADD':'$a+b$','MUL':'$a \\cdot b$','SUB':'$a-b$','DIV':'$\\lfloor a/b \\rfloor$, chia cho 0 cho 0','SDIV':'Chia có dấu','MOD':'$a \\bmod b$','SMOD':'Chia lấy dư có dấu',
 'ADDMOD':'$(a+b) \\bmod c$','MULMOD':'$(a \\cdot b) \\bmod c$','EXP':'$a^b \\bmod 2^{256}$','SIGNEXTEND':'Mở rộng dấu của $b$ từ byte thứ $a$, tính từ byte thấp',
 'LT':'$a<b$','GT':'$a>b$','SLT':'$a<b$, có dấu','SGT':'$a>b$, có dấu','EQ':'$a=b$','ISZERO':'$a=0$','AND':'AND từng bit','OR':'OR từng bit','XOR':'XOR từng bit','NOT':'NOT từng bit',
 'BYTE':'Byte thứ $a$ của $b$, tính từ trái','SHL':'Dịch trái','SHR':'Dịch phải','SAR':'Dịch phải số học','CLZ':'Số bit 0 đứng đầu (Mục~\\ref{sec:ch13-mh-clz})',
 'KECCAK256':'Keccak-256 của một vùng bộ nhớ','ADDRESS':'Địa chỉ đang chạy','BALANCE':'Số dư của một địa chỉ','ORIGIN':'Người gửi giao dịch','CALLER':'Người gọi khung hiện tại','CALLVALUE':'Lượng wei gửi kèm',
 'CALLDATALOAD':'32 byte dữ liệu gọi','CALLDATASIZE':'Độ dài dữ liệu gọi','CALLDATACOPY':'Chép dữ liệu gọi vào bộ nhớ','CODESIZE':'Độ dài mã đang chạy','CODECOPY':'Chép mã vào bộ nhớ','GASPRICE':'Giá gas thực trả',
 'EXTCODESIZE':'Độ dài mã của địa chỉ khác','EXTCODECOPY':'Chép mã của địa chỉ khác','RETURNDATASIZE':'Độ dài dữ liệu trả về của lời gọi trước','RETURNDATACOPY':'Chép dữ liệu trả về','EXTCODEHASH':'Hash mã của địa chỉ khác',
 'BLOCKHASH':'Hash của một trong 256 khối gần nhất','COINBASE':'Người nhận phí','TIMESTAMP':'Thời gian của khối','NUMBER':'Số khối','DIFFICULTY':'\\texttt{PREVRANDAO}: giá trị RANDAO','GASLIMIT':'Giới hạn gas của khối',
 'CHAINID':'Mã chuỗi','SELFBALANCE':'Số dư của chính hợp đồng','BASEFEE':'Base fee của khối','BLOBHASH':'Versioned hash của blob thứ $a$','BLOBBASEFEE':'Giá blob gas',
 'POP':'Bỏ phần tử đỉnh','MLOAD':'Đọc 32 byte bộ nhớ','MSTORE':'Ghi 32 byte bộ nhớ','MSTORE8':'Ghi 1 byte bộ nhớ','SLOAD':'Đọc slot lưu trữ','SSTORE':'Ghi slot lưu trữ','JUMP':'Nhảy','JUMPI':'Nhảy có điều kiện',
 'PC':'Bộ đếm chương trình','MSIZE':'Kích thước bộ nhớ đã dùng','GAS':'Gas còn lại','JUMPDEST':'Đánh dấu đích nhảy','TLOAD':'Đọc lưu trữ tạm','TSTORE':'Ghi lưu trữ tạm','MCOPY':'Chép trong bộ nhớ','PUSH0':'Đẩy 0',
 'CREATE':'Tạo hợp đồng','CALL':'Gọi','CALLCODE':'Gọi bằng mã khác, giữ ngữ cảnh (cũ)','RETURN':'Dừng, trả dữ liệu','DELEGATECALL':'Gọi bằng mã khác, giữ người gọi và giá trị','CREATE2':'Tạo hợp đồng ở địa chỉ tất định',
 'STATICCALL':'Gọi không cho thay đổi trạng thái','REVERT':'Dừng, hoàn tác, trả dữ liệu','INVALID':'Lệnh không hợp lệ, dừng bất thường','SELFDESTRUCT':'Chuyển hết số dư (EIP-6780)',
}
def dong(fn, name):
    if not fn: return ''
    if fn=='gasExpEIP158': return '10 + 50 mỗi byte của $b$'
    if fn=='gasKeccak256': return '6 mỗi từ, bộ nhớ'
    if 'memoryCopierGas' in fn: return '3 mỗi từ chép, bộ nhớ'
    if fn=='gasEip2929AccountCheck': return '+2500 nếu địa chỉ lạnh'
    if fn=='gasExtCodeCopyEIP2929': return '+2500 nếu lạnh, 3 mỗi từ, bộ nhớ'
    if fn=='pureMemoryGascost': return 'bộ nhớ'
    if fn=='gasSLoadEIP2929': return '2100 nếu lạnh, 100 nếu ấm'
    if 'SStore' in fn: return 'Hình~\\ref{fig:ch5-sstore}'
    if 'makeGasLog' in fn: return '375 + 375 mỗi chủ đề + 8 mỗi byte, bộ nhớ'
    if fn=='gasCreateEip3860': return '2 mỗi từ mã khởi tạo, bộ nhớ'
    if fn=='gasCreate2Eip3860': return '8 mỗi từ mã khởi tạo, bộ nhớ'
    if 'GasCall' in fn or fn.startswith('gasCall'): return 'lạnh +2500' + (', giá trị +9000' if name in ('CALL','CALLCODE') else '') + (', tài khoản mới +25000' if name=='CALL' else '') + ', bộ nhớ, gas cho khung con'
    if 'Selfdestruct' in fn: return 'lạnh +2600, tài khoản mới +25000'
    raise SystemExit('chưa có mô tả: '+fn)
rows=[l.rstrip('\n').split('\t') for l in open('code/phuluc/ket-qua/lenh.tsv') if not l.startswith('#')]
gop={'PUSH':('60--7f','PUSH1--PUSH32','Đẩy 1 tới 32 byte theo sau lệnh','0','1'),
     'DUP':('80--8f','DUP1--DUP16','Nhân bản phần tử thứ $n$','$n$','$n+1$'),
     'SWAP':('90--9f','SWAP1--SWAP16','Đổi đỉnh với phần tử thứ $n+1$','$n+1$','$n+1$'),
     'LOG':('a0--a4','LOG0--LOG4','Phát sự kiện có $n$ chủ đề','$n+2$','0')}
out=[]; da=set()
nhom=[('00','Dừng và số học'),('10','So sánh và bit'),('20','Băm'),('30','Môi trường'),('40','Khối'),('50','Ngăn xếp, bộ nhớ, lưu trữ, luồng'),('60','Đẩy, nhân bản, hoán đổi'),('a0','Sự kiện'),('f0','Hệ thống')]
cur=None
for c,name,cg,fn,i,o,f in rows:
    g=[k for k,_ in nhom if int(c,16)>=int(k,16)][-1]
    if g!=cur:
        cur=g; out.append(('' if not out else '\\midrule')+'\\multicolumn{6}{@{}l}{\\textit{%s}} \\\\' % dict(nhom)[g])
    k=re.match(r'(PUSH|DUP|SWAP|LOG)\d+$',name) if name!='PUSH0' else None
    if k:
        k=k[1]
        if k in da: continue
        da.add(k); a,b,m,ii,oo=gop[k]
        out.append(f'\\texttt{{{a}}} & \\texttt{{{b}}} & {ii} & {oo} & {cg} & {m}{"; "+dong(fn,name) if fn else ""} \\\\'); continue
    d=dong(fn,name); m=MO_TA[name]
    nm=name.replace('_','\\_')
    out.append(f'\\texttt{{{c}}} & \\texttt{{{nm}}} & {i} & {o} & {cg} & {m}{"; "+d if d else ""}{"" if f=="Frontier" else " ("+f+")"} \\\\')
m='chapters/phuluc-d/main.tex'; t=open(m,encoding='utf8').read()
i=t.index('%%BANG\n')+len('%%BANG\n'); j=t.index('%%HETBANG')
open(m,'w',encoding='utf8').write(t[:i]+'\n'.join(out)+'\n'+t[j:])
print(len(rows),'lệnh,',len(out),'dòng')
