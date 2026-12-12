//go:build purego || !cgo

package zvec

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"sync/atomic"
	"unsafe"
)

// ErrorCode represents a zvec error code.
type ErrorCode int

const (
	OK                 ErrorCode = 0
	NotFound           ErrorCode = 1
	AlreadyExists      ErrorCode = 2
	InvalidArgument    ErrorCode = 3
	PermissionDenied   ErrorCode = 4
	FailedPrecondition ErrorCode = 5
	ResourceExhausted  ErrorCode = 6
	Unavailable        ErrorCode = 7
	InternalError      ErrorCode = 8
	NotSupported       ErrorCode = 9
	Unknown            ErrorCode = 10
)

func (c ErrorCode) String() string {
	switch c {
	case OK:
		return "OK"
	case NotFound:
		return "NotFound"
	case AlreadyExists:
		return "AlreadyExists"
	case InvalidArgument:
		return "InvalidArgument"
	case PermissionDenied:
		return "PermissionDenied"
	case FailedPrecondition:
		return "FailedPrecondition"
	case ResourceExhausted:
		return "ResourceExhausted"
	case Unavailable:
		return "Unavailable"
	case InternalError:
		return "InternalError"
	case NotSupported:
		return "NotSupported"
	case Unknown:
		return "Unknown"
	default:
		return "Unknown"
	}
}

// Error represents a zvec error with code and message.
type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("zvec error [%s]: %s", e.Code, e.Message)
}

var (
	ErrNotFound           = &Error{Code: NotFound, Message: "resource not found"}
	ErrAlreadyExists      = &Error{Code: AlreadyExists, Message: "resource already exists"}
	ErrInvalidArgument    = &Error{Code: InvalidArgument, Message: "invalid argument"}
	ErrPermissionDenied   = &Error{Code: PermissionDenied, Message: "permission denied"}
	ErrFailedPrecondition = &Error{Code: FailedPrecondition, Message: "failed precondition"}
	ErrResourceExhausted  = &Error{Code: ResourceExhausted, Message: "resource exhausted"}
	ErrUnavailable        = &Error{Code: Unavailable, Message: "unavailable"}
	ErrInternalError      = &Error{Code: InternalError, Message: "internal error"}
	ErrNotSupported       = &Error{Code: NotSupported, Message: "not supported"}
	ErrUnknown            = &Error{Code: Unknown, Message: "unknown error"}
)

func IsNotFound(err error) bool {
	var zvecErr *Error
	return errors.As(err, &zvecErr) && zvecErr.Code == NotFound
}

func IsAlreadyExists(err error) bool {
	var zvecErr *Error
	return errors.As(err, &zvecErr) && zvecErr.Code == AlreadyExists
}

func IsInvalidArgument(err error) bool {
	var zvecErr *Error
	return errors.As(err, &zvecErr) && zvecErr.Code == InvalidArgument
}

func toError(code int32) error {
	if code == int32(OK) {
		return nil
	}

	message := ErrorCode(code).String()
	if puregoFns.getLastError != nil && puregoFns.free != nil {
		var cMsg unsafe.Pointer
		if puregoFns.getLastError(&cMsg) == int32(OK) && cMsg != nil {
			message = cStringFromPointer(cMsg)
			puregoFns.free(cMsg)
		}
	}

	return &Error{Code: ErrorCode(code), Message: message}
}

// lockErrorThread keeps a native call and its subsequent thread-local error
// lookup on the same OS thread.
func lockErrorThread() func() {
	runtime.LockOSThread()
	return runtime.UnlockOSThread
}

// ErrClosed is returned when an operation is attempted on a Collection whose
// Close or Destroy has already completed (or is completing concurrently).
var ErrClosed = &Error{Code: FailedPrecondition, Message: "collection is closed"}

func invalidArgumentError(message string) error {
	return &Error{Code: InvalidArgument, Message: message}
}

// DataType represents the data type of a field.
type DataType uint32

const (
	DataTypeUndefined        DataType = 0
	DataTypeBinary           DataType = 1
	DataTypeString           DataType = 2
	DataTypeBool             DataType = 3
	DataTypeInt32            DataType = 4
	DataTypeInt64            DataType = 5
	DataTypeUint32           DataType = 6
	DataTypeUint64           DataType = 7
	DataTypeFloat            DataType = 8
	DataTypeDouble           DataType = 9
	DataTypeVectorBinary32   DataType = 20
	DataTypeVectorBinary64   DataType = 21
	DataTypeVectorFP16       DataType = 22
	DataTypeVectorFP32       DataType = 23
	DataTypeVectorFP64       DataType = 24
	DataTypeVectorInt4       DataType = 25
	DataTypeVectorInt8       DataType = 26
	DataTypeVectorInt16      DataType = 27
	DataTypeVectorUint8      DataType = 28
	DataTypeSparseVectorFP16 DataType = 30
	DataTypeSparseVectorFP32 DataType = 31
	DataTypeArrayBinary      DataType = 40
	DataTypeArrayString      DataType = 41
	DataTypeArrayBool        DataType = 42
	DataTypeArrayInt32       DataType = 43
	DataTypeArrayInt64       DataType = 44
	DataTypeArrayUint32      DataType = 45
	DataTypeArrayUint64      DataType = 46
	DataTypeArrayFloat       DataType = 47
	DataTypeArrayDouble      DataType = 48
)

func (d DataType) String() string {
	switch d {
	case DataTypeUndefined:
		return "Undefined"
	case DataTypeBinary:
		return "Binary"
	case DataTypeString:
		return "String"
	case DataTypeBool:
		return "Bool"
	case DataTypeInt32:
		return "Int32"
	case DataTypeInt64:
		return "Int64"
	case DataTypeUint32:
		return "Uint32"
	case DataTypeUint64:
		return "Uint64"
	case DataTypeFloat:
		return "Float"
	case DataTypeDouble:
		return "Double"
	case DataTypeVectorFP32:
		return "VectorFP32"
	default:
		return "Unknown"
	}
}

// IndexType represents the type of index.
type IndexType uint32

const (
	IndexTypeUndefined IndexType = 0
	IndexTypeHNSW      IndexType = 1
	IndexTypeIVF       IndexType = 2
	IndexTypeFlat      IndexType = 3
	IndexTypeDiskANN   IndexType = 5
	IndexTypeVamana    IndexType = 6
	IndexTypeIVFRaBitQ IndexType = 7
	IndexTypeInvert    IndexType = 10
	IndexTypeFTS       IndexType = 11
)

func (i IndexType) String() string {
	switch i {
	case IndexTypeUndefined:
		return "Undefined"
	case IndexTypeHNSW:
		return "HNSW"
	case IndexTypeIVF:
		return "IVF"
	case IndexTypeFlat:
		return "Flat"
	case IndexTypeDiskANN:
		return "DiskANN"
	case IndexTypeVamana:
		return "Vamana"
	case IndexTypeIVFRaBitQ:
		return "IVF_RABITQ"
	case IndexTypeInvert:
		return "Invert"
	case IndexTypeFTS:
		return "FTS"
	default:
		return "Unknown"
	}
}

// MetricType represents the distance metric type.
type MetricType uint32

const (
	MetricTypeUndefined MetricType = 0
	MetricTypeL2        MetricType = 1
	MetricTypeIP        MetricType = 2
	MetricTypeCosine    MetricType = 3
	MetricTypeMIPSL2    MetricType = 4
)

func (m MetricType) String() string {
	switch m {
	case MetricTypeUndefined:
		return "Undefined"
	case MetricTypeL2:
		return "L2"
	case MetricTypeIP:
		return "IP"
	case MetricTypeCosine:
		return "Cosine"
	case MetricTypeMIPSL2:
		return "MIPSL2"
	default:
		return "Unknown"
	}
}

// QuantizeType represents the quantization type.
type QuantizeType uint32

const (
	QuantizeTypeUndefined QuantizeType = 0
	QuantizeTypeFP16      QuantizeType = 1
	QuantizeTypeInt8      QuantizeType = 2
	QuantizeTypeInt4      QuantizeType = 3
	QuantizeTypeRABITQ    QuantizeType = 4
	QuantizeTypePQ        QuantizeType = 8
)

func (q QuantizeType) String() string {
	switch q {
	case QuantizeTypeUndefined:
		return "Undefined"
	case QuantizeTypeFP16:
		return "FP16"
	case QuantizeTypeInt8:
		return "Int8"
	case QuantizeTypeInt4:
		return "Int4"
	case QuantizeTypeRABITQ:
		return "RABITQ"
	case QuantizeTypePQ:
		return "PQ"
	default:
		return "Unknown"
	}
}

// LogLevel represents the log level.
type LogLevel int

const (
	LogLevelDebug LogLevel = 0
	LogLevelInfo  LogLevel = 1
	LogLevelWarn  LogLevel = 2
	LogLevelError LogLevel = 3
	LogLevelFatal LogLevel = 4
)

func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "Debug"
	case LogLevelInfo:
		return "Info"
	case LogLevelWarn:
		return "Warn"
	case LogLevelError:
		return "Error"
	case LogLevelFatal:
		return "Fatal"
	default:
		return "Unknown"
	}
}

// DocOperator represents the document operation type.
type DocOperator int

const (
	DocOpInsert DocOperator = 0
	DocOpUpdate DocOperator = 1
	DocOpUpsert DocOperator = 2
	DocOpDelete DocOperator = 3
)

func (d DocOperator) String() string {
	switch d {
	case DocOpInsert:
		return "Insert"
	case DocOpUpdate:
		return "Update"
	case DocOpUpsert:
		return "Upsert"
	case DocOpDelete:
		return "Delete"
	default:
		return "Unknown"
	}
}

// Initialize initializes the zvec library with optional configuration.
func Initialize(config *ConfigData) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	var cConfig unsafe.Pointer
	if config != nil {
		cConfig = config.handle
	}
	defer lockErrorThread()()
	return toError(api.initialize(cConfig))
}

// Shutdown cleans up zvec library resources.
func Shutdown() error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.shutdown())
}

// IsInitialized checks if the library has been initialized.
func IsInitialized() bool {
	api, err := puregoAPI()
	return err == nil && api.isInitialized()
}

// GetVersion returns the library version string.
func GetVersion() string {
	api, err := puregoAPI()
	if err != nil {
		return ""
	}
	return api.getVersion()
}

// CheckVersion checks if the current library version meets the minimum requirements.
func CheckVersion(major, minor, patch int) bool {
	api, err := puregoAPI()
	return err == nil && api.checkVersion(int32(major), int32(minor), int32(patch))
}

func GetVersionMajor() int {
	api, err := puregoAPI()
	if err != nil {
		return 0
	}
	return int(api.getVersionMajor())
}

func GetVersionMinor() int {
	api, err := puregoAPI()
	if err != nil {
		return 0
	}
	return int(api.getVersionMinor())
}

func GetVersionPatch() int {
	api, err := puregoAPI()
	if err != nil {
		return 0
	}
	return int(api.getVersionPatch())
}

func ClearError() {
	api, err := puregoAPI()
	if err == nil {
		api.clearError()
	}
}

// ConfigData represents global zvec configuration.
type ConfigData struct {
	handle unsafe.Pointer
}

func NewConfigData() *ConfigData {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.configDataCreate()
	if handle == nil {
		return nil
	}
	return &ConfigData{handle: handle}
}

func (c *ConfigData) Destroy() {
	if c != nil && c.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.configDataDestroy(c.handle)
		}
		c.handle = nil
	}
}

func (c *ConfigData) SetMemoryLimit(bytes uint64) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if c == nil || c.handle == nil {
		return invalidArgumentError("config data is nil")
	}
	defer lockErrorThread()()
	return toError(api.configDataSetMemoryLimit(c.handle, bytes))
}

func (c *ConfigData) GetMemoryLimit() uint64 {
	api, err := puregoAPI()
	if err != nil || c == nil || c.handle == nil {
		return 0
	}
	return api.configDataGetMemoryLimit(c.handle)
}

func (c *ConfigData) SetQueryThreadCount(count uint32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if c == nil || c.handle == nil {
		return invalidArgumentError("config data is nil")
	}
	defer lockErrorThread()()
	return toError(api.configDataSetQueryThreadCount(c.handle, count))
}

func (c *ConfigData) GetQueryThreadCount() uint32 {
	api, err := puregoAPI()
	if err != nil || c == nil || c.handle == nil {
		return 0
	}
	return api.configDataGetQueryThreadCount(c.handle)
}

func (c *ConfigData) SetOptimizeThreadCount(count uint32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if c == nil || c.handle == nil {
		return invalidArgumentError("config data is nil")
	}
	defer lockErrorThread()()
	return toError(api.configDataSetOptimizeThreadCount(c.handle, count))
}

func (c *ConfigData) GetOptimizeThreadCount() uint32 {
	api, err := puregoAPI()
	if err != nil || c == nil || c.handle == nil {
		return 0
	}
	return api.configDataGetOptimizeThreadCount(c.handle)
}

func (c *ConfigData) SetFTSBruteForceByKeysRatio(ratio float32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if c == nil || c.handle == nil {
		return invalidArgumentError("config data is nil")
	}
	defer lockErrorThread()()
	return toError(api.configDataSetFTSBruteForceRatio(c.handle, ratio))
}

func (c *ConfigData) GetFTSBruteForceByKeysRatio() float32 {
	api, err := puregoAPI()
	if err != nil || c == nil || c.handle == nil {
		return 0
	}
	return api.configDataGetFTSBruteForceRatio(c.handle)
}

func (c *ConfigData) SetConsoleLog(level LogLevel) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if c == nil || c.handle == nil {
		return invalidArgumentError("config data is nil")
	}
	logConfig := api.configLogCreateConsole(int32(level))
	if logConfig == nil {
		return &Error{Code: InternalError, Message: "failed to create console log config"}
	}
	defer lockErrorThread()()
	err = toError(api.configDataSetLogConfig(c.handle, logConfig))
	if err != nil {
		api.configLogDestroy(logConfig)
	}
	return err
}

func (c *ConfigData) SetFileLog(level LogLevel, dir, basename string, fileSizeMB, overdueDays uint32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if c == nil || c.handle == nil {
		return invalidArgumentError("config data is nil")
	}
	dirBuf := nullTerminatedBytes(dir)
	basenameBuf := nullTerminatedBytes(basename)
	logConfig := api.configLogCreateFile(
		int32(level),
		unsafe.Pointer(&dirBuf[0]),
		unsafe.Pointer(&basenameBuf[0]),
		fileSizeMB,
		overdueDays,
	)
	runtime.KeepAlive(dirBuf)
	runtime.KeepAlive(basenameBuf)
	if logConfig == nil {
		return &Error{Code: InternalError, Message: "failed to create file log config"}
	}
	defer lockErrorThread()()
	err = toError(api.configDataSetLogConfig(c.handle, logConfig))
	if err != nil {
		api.configLogDestroy(logConfig)
	}
	return err
}

// IndexParams wraps zvec_index_params_t.
type IndexParams struct {
	handle unsafe.Pointer
}

// PqQuantizerParams configures IVF product quantization.
//
// PQ supports FP32 IVF fields with the L2, IP or COSINE metrics. NumChunk must
// be positive and must not exceed the vector dimension, and NumBits must be 4
// or 8. PQ4 requires the dimension to be divisible by NumChunk, and FastScan
// requires PQ4. EnableRotate selects learned OPQ. OpqIter and OpqPQIter must be
// positive whether or not EnableRotate is set.
//
// Available since zvec v0.8.1 (c_api: zvec_pq_quantizer_params_t).
type PqQuantizerParams struct {
	NumChunk     int
	NumBits      int
	EnableRotate bool
	FastScan     bool
	OpqIter      uint32
	OpqPQIter    uint32
}

// DefaultPqQuantizerParams returns the engine defaults for IVF product
// quantization, mirroring ZVEC_PQ_QUANTIZER_PARAMS_DEFAULT.
//
// Available since zvec v0.8.1.
func DefaultPqQuantizerParams() PqQuantizerParams {
	return PqQuantizerParams{
		NumChunk:     8,
		NumBits:      8,
		EnableRotate: false,
		FastScan:     false,
		OpqIter:      5,
		OpqPQIter:    4,
	}
}

// NewPQ4QuantizerParams returns PQ parameters with four bits per chunk code
// word, the compact end of the accuracy/memory trade-off. PQ4 requires the
// vector dimension to be divisible by numChunk, and FastScan requires PQ4.
//
// Available since zvec v0.8.1.
func NewPQ4QuantizerParams(numChunk int) PqQuantizerParams {
	pq := DefaultPqQuantizerParams()
	pq.NumChunk = numChunk
	pq.NumBits = 4
	return pq
}

// NewPQ8QuantizerParams returns PQ parameters with eight bits per chunk code
// word, the accurate end of the accuracy/memory trade-off.
//
// Available since zvec v0.8.1.
func NewPQ8QuantizerParams(numChunk int) PqQuantizerParams {
	pq := DefaultPqQuantizerParams()
	pq.NumChunk = numChunk
	pq.NumBits = 8
	return pq
}

// zvecPqQuantizerParams mirrors the C layout of zvec_pq_quantizer_params_t.
// The two bools are followed by explicit padding so opqIter keeps the 4-byte
// alignment the C struct gives it.
type zvecPqQuantizerParams struct {
	numChunk     int32
	numBits      int32
	enableRotate bool
	fastScan     bool
	_            [2]byte
	opqIter      uint32
	opqPQIter    uint32
}

func (pq PqQuantizerParams) toNative() zvecPqQuantizerParams {
	return zvecPqQuantizerParams{
		numChunk:     int32(pq.NumChunk),
		numBits:      int32(pq.NumBits),
		enableRotate: pq.EnableRotate,
		fastScan:     pq.FastScan,
		opqIter:      pq.OpqIter,
		opqPQIter:    pq.OpqPQIter,
	}
}

func (raw *zvecPqQuantizerParams) toGo() PqQuantizerParams {
	return PqQuantizerParams{
		NumChunk:     int(raw.numChunk),
		NumBits:      int(raw.numBits),
		EnableRotate: raw.enableRotate,
		FastScan:     raw.fastScan,
		OpqIter:      raw.opqIter,
		OpqPQIter:    raw.opqPQIter,
	}
}

func newIndexParams(indexType IndexType) (*IndexParams, error) {
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	handle := api.indexParamsCreate(uint32(indexType))
	if handle == nil {
		return nil, &Error{Code: InternalError, Message: "failed to create index params"}
	}
	return &IndexParams{handle: handle}, nil
}

func NewIndexParams(indexType IndexType) *IndexParams {
	params, _ := newIndexParams(indexType)
	return params
}

func NewHNSWIndexParams(metric MetricType, m, efConstruction int) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeHNSW)
	if err != nil {
		return nil, err
	}
	if err := params.SetMetricType(metric); err != nil {
		params.Destroy()
		return nil, err
	}
	if err := params.SetHNSWParams(m, efConstruction); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

func NewInvertIndexParams(enableRangeOpt, enableWildcard bool) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeInvert)
	if err != nil {
		return nil, err
	}
	if err := params.SetInvertParams(enableRangeOpt, enableWildcard); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

func NewIVFIndexParams(metric MetricType, nList, nIters int, useSoar bool) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeIVF)
	if err != nil {
		return nil, err
	}
	if err := params.SetMetricType(metric); err != nil {
		params.Destroy()
		return nil, err
	}
	if err := params.SetIVFParams(nList, nIters, useSoar); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

// NewIVFRaBitQIndexParams creates IVF RaBitQ index parameters with the specified
// metric type and parameters.
//
// Available since zvec v0.7.0 (c_api: zvec_index_params_set_ivf_rabitq_params).
func NewIVFRaBitQIndexParams(metric MetricType, nlist, totalBits, sampleCount int) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeIVFRaBitQ)
	if err != nil {
		return nil, err
	}
	if err := params.SetMetricType(metric); err != nil {
		params.Destroy()
		return nil, err
	}
	if err := params.SetIVFRaBitQParams(nlist, totalBits, sampleCount); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

// NewIVFPQIndexParams creates IVF index parameters quantized with product
// quantization: the metric type, the IVF parameters and the PQ configuration.
//
// Available since zvec v0.8.1 (c_api: zvec_index_params_set_quantizer_pq).
func NewIVFPQIndexParams(metric MetricType, nList, nIters int, useSoar bool, pq PqQuantizerParams) (*IndexParams, error) {
	params, err := NewIVFIndexParams(metric, nList, nIters, useSoar)
	if err != nil {
		return nil, err
	}
	if err := params.SetQuantizerPQ(pq); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

func NewFlatIndexParams(metric MetricType) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeFlat)
	if err != nil {
		return nil, err
	}
	if err := params.SetMetricType(metric); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

func NewDiskANNIndexParams(metric MetricType, maxDegree, listSize, pqChunkNum int) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeDiskANN)
	if err != nil {
		return nil, err
	}
	if err := params.SetMetricType(metric); err != nil {
		params.Destroy()
		return nil, err
	}
	if err := params.SetDiskANNParams(maxDegree, listSize, pqChunkNum); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

func NewFTSIndexParams(tokenizerName string, filters []string, extraParams string) (*IndexParams, error) {
	params, err := newIndexParams(IndexTypeFTS)
	if err != nil {
		return nil, err
	}
	if err := params.SetFTSParams(tokenizerName, filters, extraParams); err != nil {
		params.Destroy()
		return nil, err
	}
	return params, nil
}

func (p *IndexParams) Destroy() {
	if p == nil || p.handle == nil {
		return
	}
	if api, err := puregoAPI(); err == nil {
		api.indexParamsDestroy(p.handle)
	}
	p.handle = nil
}

func (p *IndexParams) GetType() IndexType {
	if p == nil || p.handle == nil {
		return IndexTypeUndefined
	}
	api, err := puregoAPI()
	if err != nil {
		return IndexTypeUndefined
	}
	return IndexType(api.indexParamsGetType(p.handle))
}

func (p *IndexParams) SetMetricType(metric MetricType) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetMetricType(p.handle, uint32(metric)))
}

func (p *IndexParams) GetMetricType() MetricType {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return MetricTypeUndefined
	}
	return MetricType(api.indexParamsGetMetricType(p.handle))
}

func (p *IndexParams) SetQuantizeType(quantize QuantizeType) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetQuantizeType(p.handle, uint32(quantize)))
}

func (p *IndexParams) GetQuantizeType() QuantizeType {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return QuantizeTypeUndefined
	}
	return QuantizeType(api.indexParamsGetQuantizeType(p.handle))
}

// SetQuantizerPQ sets the IVF product-quantization configuration and switches
// the quantize type to QuantizeTypePQ. The C setter copies the values but leaves
// the quantize type alone, and PQ settings stored on an index that does not
// quantize with PQ are ignored silently, so the type is set here.
//
// Only IVF index params accept this option — NewIVFPQIndexParams is the
// shorthand — so every other index type returns InvalidArgument. HNSW can still
// quantize with PQ, but only with the engine defaults: use NewHNSWIndexParams
// followed by SetQuantizeType(QuantizeTypePQ).
//
// Available since zvec v0.8.1 (c_api: zvec_index_params_set_quantizer_pq).
func (p *IndexParams) SetQuantizerPQ(pq PqQuantizerParams) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	raw := pq.toNative()
	defer lockErrorThread()()
	if err := toError(api.indexParamsSetQuantizerPQ(p.handle, unsafe.Pointer(&raw))); err != nil {
		return err
	}
	return p.SetQuantizeType(QuantizeTypePQ)
}

// GetQuantizerPQ returns the IVF product-quantization configuration.
//
// Non-IVF params return InvalidArgument; the value is meaningful once
// SetQuantizerPQ has selected QuantizeTypePQ.
//
// Available since zvec v0.8.1 (c_api: zvec_index_params_get_quantizer_pq).
func (p *IndexParams) GetQuantizerPQ() (PqQuantizerParams, error) {
	api, err := puregoAPI()
	if err != nil {
		return PqQuantizerParams{}, err
	}
	var raw zvecPqQuantizerParams
	defer lockErrorThread()()
	if err := toError(api.indexParamsGetQuantizerPQ(p.handle, unsafe.Pointer(&raw))); err != nil {
		return PqQuantizerParams{}, err
	}
	return raw.toGo(), nil
}

func (p *IndexParams) SetHNSWParams(m, efConstruction int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetHNSWParams(p.handle, int32(m), int32(efConstruction)))
}

func (p *IndexParams) GetHNSWM() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.indexParamsGetHNSWM(p.handle))
}

func (p *IndexParams) GetHNSWEfConstruction() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.indexParamsGetHNSWEfConstruction(p.handle))
}

func (p *IndexParams) SetDiskANNParams(maxDegree, listSize, pqChunkNum int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetDiskANNParams(p.handle, int32(maxDegree), int32(listSize), int32(pqChunkNum)))
}

func (p *IndexParams) GetDiskANNMaxDegree() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.indexParamsGetDiskANNMaxDegree(p.handle))
}

func (p *IndexParams) GetDiskANNListSize() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.indexParamsGetDiskANNListSize(p.handle))
}

func (p *IndexParams) GetDiskANNPQChunkNum() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.indexParamsGetDiskANNPQChunkNum(p.handle))
}

func (p *IndexParams) SetIVFParams(nList, nIters int, useSoar bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetIVFParams(p.handle, int32(nList), int32(nIters), useSoar))
}

// SetIVFRaBitQParams sets IVF RaBitQ specific parameters.
// totalBits is 1-9; 0 selects the engine default of 7.
// A sampleCount of 0 means all vectors are used for training.
//
// Available since zvec v0.7.0 (c_api: zvec_index_params_set_ivf_rabitq_params).
func (p *IndexParams) SetIVFRaBitQParams(nlist, totalBits, sampleCount int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetIVFRaBitQParams(p.handle, int32(nlist), int32(totalBits), int32(sampleCount)))
}

// GetIVFRaBitQParams returns the IVF RaBitQ parameters:
// nlist (cluster centers), totalBits (RaBitQ quantization bits) and
// sampleCount (training sample count, 0 means all vectors).
//
// Available since zvec v0.7.0 (c_api: zvec_index_params_get_ivf_rabitq_params).
func (p *IndexParams) GetIVFRaBitQParams() (nlist, totalBits, sampleCount int, err error) {
	api, apiErr := puregoAPI()
	if apiErr != nil {
		err = apiErr
		return
	}
	var cNlist, cTotalBits, cSampleCount int32
	defer lockErrorThread()()
	err = toError(api.indexParamsGetIVFRaBitQParams(p.handle, &cNlist, &cTotalBits, &cSampleCount))
	if err != nil {
		return
	}
	return int(cNlist), int(cTotalBits), int(cSampleCount), nil
}

// SetVamanaTwoPassBuild enables or disables Vamana two-pass graph construction.
//
// Available since zvec v0.7.0 (c_api: zvec_index_params_set_vamana_two_pass_build).
func (p *IndexParams) SetVamanaTwoPassBuild(twoPassBuild bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetVamanaTwoPassBuild(p.handle, twoPassBuild))
}

// GetVamanaTwoPassBuild returns whether Vamana two-pass graph construction is enabled.
//
// Available since zvec v0.7.0 (c_api: zvec_index_params_get_vamana_two_pass_build).
func (p *IndexParams) GetVamanaTwoPassBuild() bool {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return false
	}
	return api.indexParamsGetVamanaTwoPassBuild(p.handle)
}

func (p *IndexParams) SetInvertParams(enableRangeOpt, enableWildcard bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.indexParamsSetInvertParams(p.handle, enableRangeOpt, enableWildcard))
}

func (p *IndexParams) SetFTSParams(tokenizerName string, filters []string, extraParams string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if p == nil || p.handle == nil {
		return invalidArgumentError("index params is nil")
	}

	tokenizerBuf, cTokenizer := optionalCString(tokenizerName)
	extraBuf, cExtra := optionalCString(extraParams)
	var cFilters unsafe.Pointer
	if len(filters) > 0 {
		cFilters = api.stringArrayCreate(uintptr(len(filters)))
		if cFilters == nil {
			return &Error{Code: InternalError, Message: "failed to create FTS filter array"}
		}
		defer api.stringArrayDestroy(cFilters)
		for i, filter := range filters {
			api.stringArrayAdd(cFilters, uintptr(i), filter)
		}
	}
	defer lockErrorThread()()

	err = toError(api.indexParamsSetFTSParams(p.handle, cTokenizer, cFilters, cExtra))
	runtime.KeepAlive(tokenizerBuf)
	runtime.KeepAlive(extraBuf)
	return err
}

func (p *IndexParams) GetFTSParams() (tokenizerName string, filters []string, extraParams string, err error) {
	api, apiErr := puregoAPI()
	if apiErr != nil {
		err = apiErr
		return
	}
	if p == nil || p.handle == nil {
		err = invalidArgumentError("index params is nil")
		return
	}

	var cTokenizer, cFilters, cExtra unsafe.Pointer
	defer lockErrorThread()()
	err = toError(api.indexParamsGetFTSParams(p.handle, &cTokenizer, &cFilters, &cExtra))
	if err != nil {
		return
	}
	tokenizerName = cStringFromPointer(cTokenizer)
	extraParams = cStringFromPointer(cExtra)
	if cFilters != nil {
		defer api.stringArrayDestroy(cFilters)
		filters = readZvecStringArray(cFilters)
	}
	return
}

// FieldSchema wraps zvec_field_schema_t.
type FieldSchema struct {
	handle          unsafe.Pointer
	owned           bool
	owner           *CollectionSchema
	ownerGeneration uint64
}

func (f *FieldSchema) validHandle() unsafe.Pointer {
	if f == nil || f.handle == nil {
		return nil
	}
	if f.owner != nil && (f.owner.handle == nil || f.owner.generation != f.ownerGeneration) {
		f.handle = nil
		f.owner = nil
		return nil
	}
	return f.handle
}

func NewFieldSchema(name string, dataType DataType, nullable bool, dimension uint32) *FieldSchema {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.fieldSchemaCreate(name, uint32(dataType), nullable, dimension)
	if handle == nil {
		return nil
	}
	return &FieldSchema{handle: handle, owned: true}
}

func (f *FieldSchema) Destroy() {
	if f == nil {
		return
	}
	handle := f.validHandle()
	if handle != nil && f.owned {
		if api, err := puregoAPI(); err == nil {
			api.fieldSchemaDestroy(handle)
		}
	}
	f.handle = nil
	f.owner = nil
}

func (f *FieldSchema) GetName() string {
	api, err := puregoAPI()
	handle := f.validHandle()
	if err != nil || handle == nil {
		return ""
	}
	return api.fieldSchemaGetName(handle)
}

func (f *FieldSchema) SetName(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	handle := f.validHandle()
	if handle == nil {
		return invalidArgumentError("field schema is no longer valid")
	}
	defer lockErrorThread()()
	return toError(api.fieldSchemaSetName(handle, name))
}

func (f *FieldSchema) GetDataType() DataType {
	api, err := puregoAPI()
	handle := f.validHandle()
	if err != nil || handle == nil {
		return DataTypeUndefined
	}
	return DataType(api.fieldSchemaGetDataType(handle))
}

func (f *FieldSchema) SetDataType(dataType DataType) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	handle := f.validHandle()
	if handle == nil {
		return invalidArgumentError("field schema is no longer valid")
	}
	defer lockErrorThread()()
	return toError(api.fieldSchemaSetDataType(handle, uint32(dataType)))
}

func (f *FieldSchema) IsNullable() bool {
	api, err := puregoAPI()
	handle := f.validHandle()
	return err == nil && handle != nil && api.fieldSchemaIsNullable(handle)
}

func (f *FieldSchema) SetNullable(nullable bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	handle := f.validHandle()
	if handle == nil {
		return invalidArgumentError("field schema is no longer valid")
	}
	defer lockErrorThread()()
	return toError(api.fieldSchemaSetNullable(handle, nullable))
}

func (f *FieldSchema) GetDimension() uint32 {
	api, err := puregoAPI()
	handle := f.validHandle()
	if err != nil || handle == nil {
		return 0
	}
	return api.fieldSchemaGetDimension(handle)
}

func (f *FieldSchema) SetDimension(dimension uint32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	handle := f.validHandle()
	if handle == nil {
		return invalidArgumentError("field schema is no longer valid")
	}
	defer lockErrorThread()()
	return toError(api.fieldSchemaSetDimension(handle, dimension))
}

func (f *FieldSchema) IsVectorField() bool {
	api, err := puregoAPI()
	handle := f.validHandle()
	return err == nil && handle != nil && api.fieldSchemaIsVectorField(handle)
}

func (f *FieldSchema) IsDenseVector() bool {
	api, err := puregoAPI()
	handle := f.validHandle()
	return err == nil && handle != nil && api.fieldSchemaIsDenseVector(handle)
}

func (f *FieldSchema) IsSparseVector() bool {
	api, err := puregoAPI()
	handle := f.validHandle()
	return err == nil && handle != nil && api.fieldSchemaIsSparseVector(handle)
}

func (f *FieldSchema) HasIndex() bool {
	api, err := puregoAPI()
	handle := f.validHandle()
	return err == nil && handle != nil && api.fieldSchemaHasIndex(handle)
}

func (f *FieldSchema) GetIndexType() IndexType {
	api, err := puregoAPI()
	handle := f.validHandle()
	if err != nil || handle == nil {
		return IndexTypeUndefined
	}
	return IndexType(api.fieldSchemaGetIndexType(handle))
}

func (f *FieldSchema) SetIndexParams(params *IndexParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("index params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	handle := f.validHandle()
	if handle == nil {
		return invalidArgumentError("field schema is no longer valid")
	}
	defer lockErrorThread()()
	return toError(api.fieldSchemaSetIndexParams(handle, params.handle))
}

// CollectionSchema wraps zvec_collection_schema_t.
type CollectionSchema struct {
	handle     unsafe.Pointer
	generation uint64
}

func NewCollectionSchema(name string) *CollectionSchema {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.collectionSchemaCreate(name)
	if handle == nil {
		return nil
	}
	return &CollectionSchema{handle: handle}
}

func (s *CollectionSchema) Destroy() {
	if s != nil && s.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.collectionSchemaDestroy(s.handle)
		}
		s.handle = nil
		s.generation++
	}
}

func (s *CollectionSchema) GetName() string {
	api, err := puregoAPI()
	if err != nil || s == nil || s.handle == nil {
		return ""
	}
	return api.collectionSchemaGetName(s.handle)
}

func (s *CollectionSchema) SetName(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionSchemaSetName(s.handle, name))
}

func (s *CollectionSchema) AddField(field *FieldSchema) error {
	fieldHandle := field.validHandle()
	if fieldHandle == nil {
		return invalidArgumentError("field schema is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.collectionSchemaAddField(s.handle, fieldHandle))
	if err == nil {
		s.generation++
	}
	return err
}

func (s *CollectionSchema) HasField(name string) bool {
	api, err := puregoAPI()
	return err == nil && s != nil && s.handle != nil && api.collectionSchemaHasField(s.handle, name)
}

func (s *CollectionSchema) GetField(name string) *FieldSchema {
	api, err := puregoAPI()
	if err != nil || s == nil || s.handle == nil {
		return nil
	}
	handle := api.collectionSchemaGetField(s.handle, name)
	if handle == nil {
		return nil
	}
	return &FieldSchema{handle: handle, owned: false, owner: s, ownerGeneration: s.generation}
}

func (s *CollectionSchema) DropField(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.collectionSchemaDropField(s.handle, name))
	if err == nil {
		s.generation++
	}
	return err
}

func (s *CollectionSchema) AddIndex(fieldName string, params *IndexParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("index params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.collectionSchemaAddIndex(s.handle, fieldName, params.handle))
	if err == nil {
		s.generation++
	}
	return err
}

func (s *CollectionSchema) DropIndex(fieldName string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.collectionSchemaDropIndex(s.handle, fieldName))
	if err == nil {
		s.generation++
	}
	return err
}

func (s *CollectionSchema) HasIndex(fieldName string) bool {
	api, err := puregoAPI()
	return err == nil && s != nil && s.handle != nil && api.collectionSchemaHasIndex(s.handle, fieldName)
}

func (s *CollectionSchema) SetMaxDocCountPerSegment(count uint64) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionSchemaSetMaxDocCountPerSeg(s.handle, count))
}

func (s *CollectionSchema) GetMaxDocCountPerSegment() uint64 {
	api, err := puregoAPI()
	if err != nil || s == nil || s.handle == nil {
		return 0
	}
	return api.collectionSchemaGetMaxDocCountPerSeg(s.handle)
}

// CollectionOptions represents options for creating or opening a collection.
type CollectionOptions struct {
	handle unsafe.Pointer
}

const maxCollectionBufferSize uint64 = 1<<32 - 1

func NewCollectionOptions() *CollectionOptions {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.collectionOptionsCreate()
	if handle == nil {
		return nil
	}
	return &CollectionOptions{handle: handle}
}

func (o *CollectionOptions) Destroy() {
	if o != nil && o.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.collectionOptionsDestroy(o.handle)
		}
		o.handle = nil
	}
}

func (o *CollectionOptions) SetEnableMmap(enable bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionOptionsSetEnableMmap(o.handle, enable))
}

func (o *CollectionOptions) GetEnableMmap() bool {
	api, err := puregoAPI()
	return err == nil && o != nil && o.handle != nil && api.collectionOptionsGetEnableMmap(o.handle)
}

func (o *CollectionOptions) SetMaxBufferSize(size uint64) error {
	if size > maxCollectionBufferSize {
		return invalidArgumentError("max buffer size exceeds the supported uint32 range")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionOptionsSetMaxBufferSize(o.handle, uintptr(size)))
}

func (o *CollectionOptions) GetMaxBufferSize() uint64 {
	api, err := puregoAPI()
	if err != nil || o == nil || o.handle == nil {
		return 0
	}
	return uint64(api.collectionOptionsGetMaxBufferSize(o.handle))
}

func (o *CollectionOptions) SetReadOnly(readOnly bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionOptionsSetReadOnly(o.handle, readOnly))
}

func (o *CollectionOptions) GetReadOnly() bool {
	api, err := puregoAPI()
	return err == nil && o != nil && o.handle != nil && api.collectionOptionsGetReadOnly(o.handle)
}

// CollectionStats holds statistics about a collection.
type CollectionStats struct {
	DocCount          uint64
	IndexCount        int
	IndexNames        []string
	IndexCompleteness []float32
}

// WriteResult holds the result of a write operation.
type WriteResult struct {
	SuccessCount uint64
	ErrorCount   uint64
}

// GroupResult holds one group of grouped vector search results.
//
// The caller owns every Doc in Docs and must call Destroy on each of them, or
// pass the groups to FreeGroupResults.
//
// Available since zvec v0.8.1 (c_api: zvec_group_result_t).
type GroupResult struct {
	// GroupByValue is the string representation of the grouping value.
	GroupByValue string
	// Docs are the group's documents, ordered by vector similarity.
	Docs []*Doc
}

// zvecGroupResult mirrors the C layout of zvec_group_result_t.
type zvecGroupResult struct {
	groupByValue unsafe.Pointer
	docs         unsafe.Pointer
	docCount     uintptr
}

// Collection represents a zvec collection.
//
// A Collection is safe for concurrent use of its data-plane operations.
// Close and Destroy are idempotent and safe to call concurrently with each
// other; closing does not wait for in-flight operations, so callers must
// ensure no goroutine is still using the Collection when Close or Destroy
// runs (mirrors the cgo backend's contract).
type Collection struct {
	handle unsafe.Pointer
	closed atomic.Bool
}

func CreateAndOpen(path string, schema *CollectionSchema, options *CollectionOptions) (*Collection, error) {
	if schema == nil || schema.handle == nil {
		return nil, invalidArgumentError("collection schema is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cOptions unsafe.Pointer
	if options != nil {
		cOptions = options.handle
	}
	var cCollection unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.collectionCreateAndOpen(path, schema.handle, cOptions, &cCollection)); err != nil {
		return nil, err
	}
	return &Collection{handle: cCollection}, nil
}

func Open(path string, options *CollectionOptions) (*Collection, error) {
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cOptions unsafe.Pointer
	if options != nil {
		cOptions = options.handle
	}
	var cCollection unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.collectionOpen(path, cOptions, &cCollection)); err != nil {
		return nil, err
	}
	return &Collection{handle: cCollection}, nil
}

// Close is idempotent and safe to call concurrently: an atomic
// compare-and-swap gate guarantees exactly one caller performs the
// teardown. Later (or racing loser) calls return nil immediately.
// Operations invoked after close return ErrClosed.
func (c *Collection) Close() error {
	if c == nil || !c.closed.CompareAndSwap(false, true) {
		return nil
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.collectionClose(c.handle))
	c.handle = nil
	return err
}

// Destroy is idempotent and safe to call concurrently, for the same
// reason as Close.
func (c *Collection) Destroy() error {
	if c == nil || !c.closed.CompareAndSwap(false, true) {
		return nil
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	destroyErr := toError(api.collectionDestroy(c.handle))
	_ = api.collectionClose(c.handle)
	c.handle = nil
	return destroyErr
}

func (c *Collection) Flush() error {
	if c.closed.Load() {
		return ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionFlush(c.handle))
}

func (c *Collection) GetSchema() (*CollectionSchema, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cSchema unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.collectionGetSchema(c.handle, &cSchema)); err != nil {
		return nil, err
	}
	return &CollectionSchema{handle: cSchema}, nil
}

func (c *Collection) GetOptions() (*CollectionOptions, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cOptions unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.collectionGetOptions(c.handle, &cOptions)); err != nil {
		return nil, err
	}
	return &CollectionOptions{handle: cOptions}, nil
}

func (c *Collection) GetStats() (*CollectionStats, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cStats unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.collectionGetStats(c.handle, &cStats)); err != nil {
		return nil, err
	}
	defer api.collectionStatsDestroy(cStats)

	indexCount := int(api.collectionStatsIndexCount(cStats))
	indexNames := make([]string, indexCount)
	indexCompleteness := make([]float32, indexCount)
	for i := 0; i < indexCount; i++ {
		indexNames[i] = cStringFromPointer(api.collectionStatsIndexName(cStats, uintptr(i)))
		indexCompleteness[i] = api.collectionStatsIndexCompleteness(cStats, uintptr(i))
	}
	return &CollectionStats{
		DocCount:          api.collectionStatsDocCount(cStats),
		IndexCount:        indexCount,
		IndexNames:        indexNames,
		IndexCompleteness: indexCompleteness,
	}, nil
}

func (c *Collection) Optimize() error {
	if c.closed.Load() {
		return ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionOptimize(c.handle))
}

func (c *Collection) CreateIndex(fieldName string, params *IndexParams) error {
	if c.closed.Load() {
		return ErrClosed
	}
	if params == nil || params.handle == nil {
		return invalidArgumentError("index params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionCreateIndex(c.handle, fieldName, params.handle))
}

func (c *Collection) DropIndex(fieldName string) error {
	if c.closed.Load() {
		return ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionDropIndex(c.handle, fieldName))
}

func (c *Collection) AddColumn(fieldSchema *FieldSchema, defaultExpr string) error {
	if c.closed.Load() {
		return ErrClosed
	}
	fieldHandle := fieldSchema.validHandle()
	if fieldHandle == nil {
		return invalidArgumentError("field schema is no longer valid")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	exprBuf, cExpr := optionalCString(defaultExpr)
	defer lockErrorThread()()
	err = toError(api.collectionAddColumn(c.handle, fieldHandle, cExpr))
	runtime.KeepAlive(exprBuf)
	return err
}

func (c *Collection) DropColumn(columnName string) error {
	if c.closed.Load() {
		return ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionDropColumn(c.handle, columnName))
}

func (c *Collection) AlterColumn(columnName, newName string, newSchema *FieldSchema) error {
	if c.closed.Load() {
		return ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	nameBuf, cNewName := optionalCString(newName)
	var cNewSchema unsafe.Pointer
	if newSchema != nil {
		cNewSchema = newSchema.validHandle()
		if cNewSchema == nil {
			return invalidArgumentError("new field schema is no longer valid")
		}
	}
	defer lockErrorThread()()
	err = toError(api.collectionAlterColumn(c.handle, columnName, cNewName, cNewSchema))
	runtime.KeepAlive(nameBuf)
	return err
}

func (c *Collection) Insert(docs []*Doc) (*WriteResult, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	return c.writeDocs(docs, puregoFns.collectionInsert)
}

func (c *Collection) Update(docs []*Doc) (*WriteResult, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	return c.writeDocs(docs, puregoFns.collectionUpdate)
}

func (c *Collection) Upsert(docs []*Doc) (*WriteResult, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	return c.writeDocs(docs, puregoFns.collectionUpsert)
}

func (c *Collection) writeDocs(docs []*Doc, fn func(unsafe.Pointer, unsafe.Pointer, uintptr, *uintptr, *uintptr) int32) (*WriteResult, error) {
	if len(docs) == 0 {
		return &WriteResult{}, nil
	}
	if _, err := puregoAPI(); err != nil {
		return nil, err
	}
	handles := make([]unsafe.Pointer, len(docs))
	for i, doc := range docs {
		if doc == nil || doc.handle == nil {
			return nil, invalidArgumentError("document is nil")
		}
		handles[i] = doc.handle
	}
	var successCount, errorCount uintptr
	defer lockErrorThread()()
	if err := toError(fn(c.handle, unsafe.Pointer(&handles[0]), uintptr(len(handles)), &successCount, &errorCount)); err != nil {
		return nil, err
	}
	runtime.KeepAlive(handles)
	return &WriteResult{SuccessCount: uint64(successCount), ErrorCount: uint64(errorCount)}, nil
}

func (c *Collection) Delete(pks []string) (*WriteResult, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	if len(pks) == 0 {
		return &WriteResult{}, nil
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	ptrs, keep := cStringArray(pks)
	var successCount, errorCount uintptr
	defer lockErrorThread()()
	err = toError(api.collectionDelete(c.handle, unsafe.Pointer(&ptrs[0]), uintptr(len(ptrs)), &successCount, &errorCount))
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(keep)
	if err != nil {
		return nil, err
	}
	return &WriteResult{SuccessCount: uint64(successCount), ErrorCount: uint64(errorCount)}, nil
}

func (c *Collection) DeleteByFilter(filter string) error {
	if c.closed.Load() {
		return ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.collectionDeleteByFilter(c.handle, filter))
}

func (c *Collection) Query(query *SearchQuery) ([]*Doc, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	if query == nil || query.handle == nil {
		return nil, invalidArgumentError("query is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cResults unsafe.Pointer
	var resultCount uintptr
	defer lockErrorThread()()
	if err := toError(api.collectionQuery(c.handle, query.handle, &cResults, &resultCount)); err != nil {
		return nil, err
	}
	return wrapDocResults(cResults, resultCount), nil
}

func (c *Collection) MultiQuery(query *MultiQuery) ([]*Doc, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	if query == nil || query.handle == nil {
		return nil, invalidArgumentError("multi query is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cResults unsafe.Pointer
	var resultCount uintptr
	defer lockErrorThread()()
	if err := toError(api.collectionMultiQuery(c.handle, query.handle, &cResults, &resultCount)); err != nil {
		return nil, err
	}
	return wrapDocResults(cResults, resultCount), nil
}

// GroupByQuery performs a vector similarity search grouped by a scalar field.
//
// The caller is responsible for calling Destroy() on each returned Doc, or
// using FreeGroupResults() to free every group at once.
//
// Available since zvec v0.8.1 (c_api: zvec_collection_group_by_query).
func (c *Collection) GroupByQuery(query *GroupBySearchQuery) ([]*GroupResult, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	if query == nil || query.handle == nil {
		return nil, invalidArgumentError("group by query is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cResults unsafe.Pointer
	var resultCount uintptr
	defer lockErrorThread()()
	if err := toError(api.collectionGroupByQuery(c.handle, query.handle, &cResults, &resultCount)); err != nil {
		return nil, err
	}
	return wrapGroupResults(cResults, resultCount), nil
}

type FetchOptions struct {
	OutputFields  []string
	IncludeVector bool
}

func (c *Collection) Fetch(primaryKeys []string, opts *FetchOptions) ([]*Doc, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	if len(primaryKeys) == 0 {
		return nil, nil
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	pkPtrs, pkKeep := cStringArray(primaryKeys)
	var fieldPtrs []unsafe.Pointer
	var fieldKeep []byte
	var cOutputFields unsafe.Pointer
	if opts != nil && len(opts.OutputFields) > 0 {
		fieldPtrs, fieldKeep = cStringArray(opts.OutputFields)
		cOutputFields = unsafe.Pointer(&fieldPtrs[0])
	}
	var includeVector bool
	if opts != nil {
		includeVector = opts.IncludeVector
	}
	var cDocs unsafe.Pointer
	var foundCount uintptr
	defer lockErrorThread()()
	err = toError(api.collectionFetch(
		c.handle,
		unsafe.Pointer(&pkPtrs[0]),
		uintptr(len(pkPtrs)),
		cOutputFields,
		uintptr(len(fieldPtrs)),
		includeVector,
		&cDocs,
		&foundCount,
	))
	runtime.KeepAlive(pkPtrs)
	runtime.KeepAlive(pkKeep)
	runtime.KeepAlive(fieldPtrs)
	runtime.KeepAlive(fieldKeep)
	if err != nil {
		return nil, err
	}
	return wrapDocResults(cDocs, foundCount), nil
}

// IteratorOptions controls document iterator behavior.
//
// Available since zvec v0.7.0 (c_api: zvec_iterator_options_t).
type IteratorOptions struct {
	handle unsafe.Pointer
}

// NewIteratorOptions creates iterator options with default values
// (all output fields, include vectors).
func NewIteratorOptions() *IteratorOptions {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.iteratorOptionsCreate()
	if handle == nil {
		return nil
	}
	return &IteratorOptions{handle: handle}
}

// Destroy releases the iterator options resources.
func (o *IteratorOptions) Destroy() {
	if o != nil && o.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.iteratorOptionsDestroy(o.handle)
		}
		o.handle = nil
	}
}

// SetOutputFields sets the scalar fields to return.
// A nil slice returns all fields; a non-nil empty slice returns no scalar
// fields (only the primary key / system columns).
func (o *IteratorOptions) SetOutputFields(fields []string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	if fields == nil {
		return toError(api.iteratorOptionsSetOutputFields(o.handle, nil, 0))
	}
	ptrs, keep := cStringArray(fields)
	var ptr unsafe.Pointer
	if len(ptrs) > 0 {
		ptr = unsafe.Pointer(&ptrs[0])
	} else {
		// Non-NULL pointer with count 0 means "no scalar fields".
		ptr = unsafe.Pointer(&ptr)
	}
	err = toError(api.iteratorOptionsSetOutputFields(o.handle, ptr, uintptr(len(ptrs))))
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(keep)
	return err
}

// SetIncludeVector sets whether to include vector fields in the returned documents.
func (o *IteratorOptions) SetIncludeVector(include bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.iteratorOptionsSetIncludeVector(o.handle, include))
}

// DocIterator iterates over all documents in a collection using an isolated
// snapshot taken at creation time (later writes are not visible).
//
// While an iterator is open, schema changes (create/drop index,
// add/alter/drop column) and destroy are rejected. Close every iterator
// before releasing the last collection handle.
//
// Available since zvec v0.7.0 (c_api: zvec_doc_iterator_t).
type DocIterator struct {
	handle unsafe.Pointer
}

// CreateIterator creates a document iterator over the collection.
// Pass nil for opts to use defaults (all fields, include vectors).
//
// Available since zvec v0.7.0 (c_api: zvec_collection_create_iterator).
func (c *Collection) CreateIterator(opts *IteratorOptions) (*DocIterator, error) {
	if c.closed.Load() {
		return nil, ErrClosed
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cOpts unsafe.Pointer
	if opts != nil {
		cOpts = opts.handle
	}
	var cIter unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.collectionCreateIterator(c.handle, cOpts, &cIter)); err != nil {
		return nil, err
	}
	return &DocIterator{handle: cIter}, nil
}

// Next advances the iterator and returns the next document.
// It returns io.EOF when iteration is complete.
// The caller is responsible for calling Destroy() on each returned Doc.
func (it *DocIterator) Next() (*Doc, error) {
	if it == nil || it.handle == nil {
		return nil, io.EOF
	}
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cDoc unsafe.Pointer
	defer lockErrorThread()()
	if err := toError(api.docIteratorNext(it.handle, &cDoc)); err != nil {
		return nil, err
	}
	if cDoc == nil {
		return nil, io.EOF
	}
	return &Doc{handle: cDoc}, nil
}

// Close releases the iterator resources.
func (it *DocIterator) Close() {
	if it != nil && it.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.docIteratorClose(it.handle)
		}
		it.handle = nil
	}
}

func wrapDocResults(cResults unsafe.Pointer, count uintptr) []*Doc {
	if cResults == nil || count == 0 {
		return nil
	}
	resultSlice := unsafe.Slice((*unsafe.Pointer)(cResults), int(count))
	docs := make([]*Doc, int(count))
	storage := make([]Doc, len(docs))
	for index := range docs {
		storage[index] = Doc{handle: resultSlice[index]}
		docs[index] = &storage[index]
	}
	// Match the cgo wrapper: free only the returned pointer array here; callers
	// still own and must Destroy/FreeDocs the individual document handles.
	if puregoFns.free != nil {
		puregoFns.free(cResults)
	}
	return docs
}

// wrapGroupResults converts a C group-result array into owned GroupResults.
//
// Unlike wrapDocResults this cannot free only the outer array: the C array owns
// the grouping values, every per-group document array and the documents
// themselves, and zvec_group_results_free is the only function that releases
// it. Ownership of each document is therefore moved into a Go Doc and the
// group's document array cleared first, so the engine's free cannot destroy
// what the caller now owns.
func wrapGroupResults(cResults unsafe.Pointer, count uintptr) []*GroupResult {
	if cResults == nil || count == 0 {
		return nil
	}
	elemSize := unsafe.Sizeof(zvecGroupResult{})
	groups := make([]*GroupResult, int(count))
	for i := uintptr(0); i < count; i++ {
		raw := (*zvecGroupResult)(unsafe.Pointer(uintptr(cResults) + i*elemSize))
		var docs []*Doc
		if raw.docs != nil && raw.docCount > 0 {
			handles := unsafe.Slice((*unsafe.Pointer)(raw.docs), int(raw.docCount))
			docs = make([]*Doc, 0, len(handles))
			for _, handle := range handles {
				if handle != nil {
					docs = append(docs, &Doc{handle: handle})
				}
			}
		}
		raw.docs = nil
		raw.docCount = 0
		groups[i] = &GroupResult{
			GroupByValue: cStringFromPointer(raw.groupByValue),
			Docs:         docs,
		}
	}
	if puregoFns.groupResultsFree != nil {
		puregoFns.groupResultsFree(cResults, count)
	}
	return groups
}

// FreeDocs is a convenience function to destroy multiple documents at once.
// Each Doc's handle is atomically claimed first, so calling FreeDocs
// concurrently or repeatedly (or mixing it with per-Doc Destroy) still
// releases every underlying document exactly once.
func FreeDocs(docs []*Doc) {
	for _, doc := range docs {
		if doc != nil {
			doc.Destroy()
		}
	}
}

// FreeGroupResults is a convenience function to destroy the documents of
// several grouped results at once.
//
// Available since zvec v0.8.1.
func FreeGroupResults(groups []*GroupResult) {
	for _, group := range groups {
		if group != nil {
			FreeDocs(group.Docs)
		}
	}
}

// Doc represents a document in zvec.
type Doc struct {
	handle unsafe.Pointer
}

func NewDoc() *Doc {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.docCreate()
	if handle == nil {
		return nil
	}
	return &Doc{handle: handle}
}

// Destroy releases the document resources.
// Destroy is safe to call concurrently or repeatedly (including via
// FreeDocs from multiple goroutines): the handle is atomically claimed, so
// the underlying document is released exactly once.
func (d *Doc) Destroy() {
	if d == nil {
		return
	}
	// handle is the first field of Doc, so &d.handle is pointer-aligned and
	// can be swapped atomically. Swap-and-check claims the handle exactly
	// once across racing Destroy calls.
	h := (*unsafe.Pointer)(unsafe.Pointer(&d.handle))
	if old := atomic.SwapPointer(h, nil); old != nil {
		if api, err := puregoAPI(); err == nil {
			api.docDestroy(old)
		}
	}
}

func (d *Doc) Clear() {
	if d != nil && d.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.docClear(d.handle)
		}
	}
}

func (d *Doc) SetPK(pk string) {
	if d != nil && d.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.docSetPK(d.handle, pk)
		}
	}
}

func (d *Doc) SetDocID(docID uint64) {
	if d != nil && d.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.docSetDocID(d.handle, docID)
		}
	}
}

func (d *Doc) SetScore(score float32) {
	if d != nil && d.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.docSetScore(d.handle, score)
		}
	}
}

func (d *Doc) SetOperator(op DocOperator) {
	if d != nil && d.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.docSetOperator(d.handle, int32(op))
		}
	}
}

func (d *Doc) AddStringField(name, value string) error {
	buf := nullTerminatedBytes(value)
	err := d.addField(name, DataTypeString, unsafe.Pointer(&buf[0]), uintptr(len(value)))
	runtime.KeepAlive(buf)
	return err
}

func (d *Doc) AddBoolField(name string, value bool) error {
	return d.addField(name, DataTypeBool, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddInt32Field(name string, value int32) error {
	return d.addField(name, DataTypeInt32, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddInt64Field(name string, value int64) error {
	return d.addField(name, DataTypeInt64, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddUint32Field(name string, value uint32) error {
	return d.addField(name, DataTypeUint32, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddUint64Field(name string, value uint64) error {
	return d.addField(name, DataTypeUint64, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddFloatField(name string, value float32) error {
	return d.addField(name, DataTypeFloat, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddDoubleField(name string, value float64) error {
	return d.addField(name, DataTypeDouble, unsafe.Pointer(&value), unsafe.Sizeof(value))
}

func (d *Doc) AddVectorFP32Field(name string, vector []float32) error {
	if len(vector) == 0 {
		return invalidArgumentError("vector cannot be empty")
	}
	err := d.addField(name, DataTypeVectorFP32, unsafe.Pointer(&vector[0]), uintptr(len(vector)*4))
	runtime.KeepAlive(vector)
	return err
}

func (d *Doc) AddBinaryField(name string, data []byte) error {
	if len(data) == 0 {
		return invalidArgumentError("binary data cannot be empty")
	}
	err := d.addField(name, DataTypeBinary, unsafe.Pointer(&data[0]), uintptr(len(data)))
	runtime.KeepAlive(data)
	return err
}

func (d *Doc) addField(name string, dataType DataType, value unsafe.Pointer, size uintptr) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if d == nil || d.handle == nil {
		return invalidArgumentError("document is nil")
	}
	defer lockErrorThread()()
	return toError(api.docAddFieldByValue(d.handle, name, uint32(dataType), value, size))
}

func (d *Doc) SetFieldNull(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.docSetFieldNull(d.handle, name))
}

func (d *Doc) RemoveField(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.docRemoveField(d.handle, name))
}

func (d *Doc) GetPK() string {
	api, err := puregoAPI()
	if err != nil || d == nil || d.handle == nil {
		return ""
	}
	cPK := api.docGetPKCopy(d.handle)
	if cPK == nil {
		return ""
	}
	defer api.free(cPK)
	return cStringFromPointer(cPK)
}

func (d *Doc) GetDocID() uint64 {
	api, err := puregoAPI()
	if err != nil || d == nil || d.handle == nil {
		return 0
	}
	return api.docGetDocID(d.handle)
}

func (d *Doc) GetScore() float32 {
	api, err := puregoAPI()
	if err != nil || d == nil || d.handle == nil {
		return 0
	}
	return api.docGetScore(d.handle)
}

func (d *Doc) GetOperator() DocOperator {
	api, err := puregoAPI()
	if err != nil || d == nil || d.handle == nil {
		return DocOpInsert
	}
	return DocOperator(api.docGetOperator(d.handle))
}

func (d *Doc) GetFieldCount() int {
	api, err := puregoAPI()
	if err != nil || d == nil || d.handle == nil {
		return 0
	}
	return int(api.docGetFieldCount(d.handle))
}

func (d *Doc) IsEmpty() bool {
	api, err := puregoAPI()
	return err == nil && d != nil && d.handle != nil && api.docIsEmpty(d.handle)
}

func (d *Doc) GetStringField(name string) (string, error) {
	ptr, size, err := d.getFieldPointer(name, DataTypeString)
	if err != nil {
		return "", err
	}
	if ptr == nil || size == 0 {
		return "", nil
	}
	return string(unsafe.Slice((*byte)(ptr), int(size))), nil
}

func (d *Doc) GetBoolField(name string) (bool, error) {
	var value bool
	err := d.getFieldBasic(name, DataTypeBool, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetInt32Field(name string) (int32, error) {
	var value int32
	err := d.getFieldBasic(name, DataTypeInt32, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetInt64Field(name string) (int64, error) {
	var value int64
	err := d.getFieldBasic(name, DataTypeInt64, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetUint32Field(name string) (uint32, error) {
	var value uint32
	err := d.getFieldBasic(name, DataTypeUint32, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetUint64Field(name string) (uint64, error) {
	var value uint64
	err := d.getFieldBasic(name, DataTypeUint64, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetFloatField(name string) (float32, error) {
	var value float32
	err := d.getFieldBasic(name, DataTypeFloat, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetDoubleField(name string) (float64, error) {
	var value float64
	err := d.getFieldBasic(name, DataTypeDouble, unsafe.Pointer(&value), unsafe.Sizeof(value))
	return value, err
}

func (d *Doc) GetVectorFP32Field(name string) ([]float32, error) {
	ptr, size, err := d.getFieldPointer(name, DataTypeVectorFP32)
	if err != nil {
		return nil, err
	}
	count := int(size) / 4
	values := unsafe.Slice((*float32)(ptr), count)
	out := make([]float32, count)
	copy(out, values)
	return out, nil
}

// GetVectorFP32FieldInto copies a vector into dst, growing it when needed.
// The returned slice remains valid after the document is destroyed.
func (d *Doc) GetVectorFP32FieldInto(name string, dst []float32) ([]float32, error) {
	ptr, size, err := d.getFieldPointer(name, DataTypeVectorFP32)
	if err != nil {
		return nil, err
	}
	count := int(size) / 4
	if cap(dst) < count {
		dst = make([]float32, count)
	} else {
		dst = dst[:count]
	}
	copy(dst, unsafe.Slice((*float32)(ptr), count))
	return dst, nil
}

// GetBinaryField returns the binary value of a field as a fresh byte slice.
func (d *Doc) GetBinaryField(name string) ([]byte, error) {
	return d.GetBinaryFieldInto(name, nil)
}

// GetBinaryFieldInto copies a binary field into dst, growing it when
// needed, mirroring GetVectorFP32FieldInto. Binary fields were previously
// write-only in the Go SDK; the value lives in native doc memory, so the
// Go copy here is mandatory for lifetime safety.
func (d *Doc) GetBinaryFieldInto(name string, dst []byte) ([]byte, error) {
	ptr, size, err := d.getFieldPointer(name, DataTypeBinary)
	if err != nil {
		return nil, err
	}
	count := int(size)
	if cap(dst) < count {
		dst = make([]byte, count)
	} else {
		dst = dst[:count]
	}
	copy(dst, unsafe.Slice((*byte)(ptr), count))
	return dst, nil
}

func (d *Doc) getFieldBasic(name string, fieldType DataType, value unsafe.Pointer, size uintptr) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.docGetFieldValueBasic(d.handle, name, uint32(fieldType), value, size))
}

func (d *Doc) getFieldPointer(name string, fieldType DataType) (unsafe.Pointer, uintptr, error) {
	api, err := puregoAPI()
	if err != nil {
		return nil, 0, err
	}
	var value unsafe.Pointer
	var size uintptr
	defer lockErrorThread()()
	if err := toError(api.docGetFieldValuePointer(d.handle, name, uint32(fieldType), &value, &size)); err != nil {
		return nil, 0, err
	}
	return value, size, nil
}

func (d *Doc) HasField(name string) bool {
	api, err := puregoAPI()
	return err == nil && d != nil && d.handle != nil && api.docHasField(d.handle, name)
}

func (d *Doc) HasFieldValue(name string) bool {
	api, err := puregoAPI()
	return err == nil && d != nil && d.handle != nil && api.docHasFieldValue(d.handle, name)
}

func (d *Doc) IsFieldNull(name string) bool {
	api, err := puregoAPI()
	return err == nil && d != nil && d.handle != nil && api.docIsFieldNull(d.handle, name)
}

func (d *Doc) GetFieldNames() ([]string, error) {
	api, err := puregoAPI()
	if err != nil {
		return nil, err
	}
	var cNames unsafe.Pointer
	var count uintptr
	defer lockErrorThread()()
	if err := toError(api.docGetFieldNames(d.handle, &cNames, &count)); err != nil {
		return nil, err
	}
	defer api.freeStrArray(cNames, count)
	nameSlice := unsafe.Slice((*unsafe.Pointer)(cNames), int(count))
	names := make([]string, int(count))
	for i := range names {
		names[i] = cStringFromPointer(nameSlice[i])
	}
	return names, nil
}

// HNSWQueryParams represents query parameters for HNSW index.
type HNSWQueryParams struct {
	handle unsafe.Pointer
}

func NewHNSWQueryParams(ef int, radius float32, isLinear, isUsingRefiner bool) *HNSWQueryParams {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.hnswQueryParamsCreate(int32(ef), radius, isLinear, isUsingRefiner)
	if handle == nil {
		return nil
	}
	return &HNSWQueryParams{handle: handle}
}

func (p *HNSWQueryParams) Destroy() {
	if p != nil && p.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.hnswQueryParamsDestroy(p.handle)
		}
		p.handle = nil
	}
}

func (p *HNSWQueryParams) SetEf(ef int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.hnswQueryParamsSetEf(p.handle, int32(ef)))
}

func (p *HNSWQueryParams) GetEf() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.hnswQueryParamsGetEf(p.handle))
}

// IVFQueryParams represents query parameters for IVF index.
type IVFQueryParams struct {
	handle unsafe.Pointer
}

func NewIVFQueryParams(nprobe int, isUsingRefiner bool, scaleFactor float32) *IVFQueryParams {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.ivfQueryParamsCreate(int32(nprobe), isUsingRefiner, scaleFactor)
	if handle == nil {
		return nil
	}
	return &IVFQueryParams{handle: handle}
}

func (p *IVFQueryParams) Destroy() {
	if p != nil && p.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.ivfQueryParamsDestroy(p.handle)
		}
		p.handle = nil
	}
}

func (p *IVFQueryParams) SetNprobe(nprobe int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.ivfQueryParamsSetNprobe(p.handle, int32(nprobe)))
}

// FlatQueryParams represents query parameters for Flat index.
type FlatQueryParams struct {
	handle unsafe.Pointer
}

func NewFlatQueryParams(isUsingRefiner bool, scaleFactor float32) *FlatQueryParams {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.flatQueryParamsCreate(isUsingRefiner, scaleFactor)
	if handle == nil {
		return nil
	}
	return &FlatQueryParams{handle: handle}
}

func (p *FlatQueryParams) Destroy() {
	if p != nil && p.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.flatQueryParamsDestroy(p.handle)
		}
		p.handle = nil
	}
}

// DiskANNQueryParams represents query parameters for DiskANN index.
type DiskANNQueryParams struct {
	handle unsafe.Pointer
}

func NewDiskANNQueryParams(listSize int) *DiskANNQueryParams {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.diskannQueryParamsCreate(int32(listSize))
	if handle == nil {
		return nil
	}
	return &DiskANNQueryParams{handle: handle}
}

func (p *DiskANNQueryParams) Destroy() {
	if p != nil && p.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.diskannQueryParamsDestroy(p.handle)
		}
		p.handle = nil
	}
}

func (p *DiskANNQueryParams) SetListSize(listSize int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.diskannQueryParamsSetListSize(p.handle, int32(listSize)))
}

func (p *DiskANNQueryParams) GetListSize() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.diskannQueryParamsGetListSize(p.handle))
}

func (p *DiskANNQueryParams) SetRadius(radius float32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.diskannQueryParamsSetRadius(p.handle, radius))
}

func (p *DiskANNQueryParams) GetRadius() float32 {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return api.diskannQueryParamsGetRadius(p.handle)
}

func (p *DiskANNQueryParams) SetIsLinear(isLinear bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.diskannQueryParamsSetIsLinear(p.handle, isLinear))
}

func (p *DiskANNQueryParams) GetIsLinear() bool {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return false
	}
	return api.diskannQueryParamsGetIsLinear(p.handle)
}

func (p *DiskANNQueryParams) SetIsUsingRefiner(isUsingRefiner bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.diskannQueryParamsSetIsUsingRefiner(p.handle, isUsingRefiner))
}

func (p *DiskANNQueryParams) GetIsUsingRefiner() bool {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return false
	}
	return api.diskannQueryParamsGetIsUsingRefiner(p.handle)
}

// IVFRaBitQQueryParams represents query parameters for IVF RaBitQ index.
//
// Available since zvec v0.7.0 (c_api: zvec_ivf_rabitq_query_params_t).
type IVFRaBitQQueryParams struct {
	handle unsafe.Pointer
}

// NewIVFRaBitQQueryParams creates a new IVF RaBitQ query parameters instance.
func NewIVFRaBitQQueryParams(nprobe int, radius float32, isLinear, isUsingRefiner bool) *IVFRaBitQQueryParams {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.ivfRabitqQueryParamsCreate(int32(nprobe), radius, isLinear, isUsingRefiner)
	if handle == nil {
		return nil
	}
	return &IVFRaBitQQueryParams{handle: handle}
}

// Destroy releases the IVF RaBitQ query parameters resources.
func (p *IVFRaBitQQueryParams) Destroy() {
	if p != nil && p.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.ivfRabitqQueryParamsDestroy(p.handle)
		}
		p.handle = nil
	}
}

// SetNprobe sets the number of probe clusters.
func (p *IVFRaBitQQueryParams) SetNprobe(nprobe int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.ivfRabitqQueryParamsSetNprobe(p.handle, int32(nprobe)))
}

// GetNprobe returns the number of probe clusters.
func (p *IVFRaBitQQueryParams) GetNprobe() int {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return int(api.ivfRabitqQueryParamsGetNprobe(p.handle))
}

// SetScaleFactor sets the candidate expansion factor used by the refiner.
func (p *IVFRaBitQQueryParams) SetScaleFactor(scaleFactor float32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.ivfRabitqQueryParamsSetScaleFactor(p.handle, scaleFactor))
}

// GetScaleFactor returns the candidate expansion factor used by the refiner.
func (p *IVFRaBitQQueryParams) GetScaleFactor() float32 {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return api.ivfRabitqQueryParamsGetScaleFactor(p.handle)
}

// SetRadius sets the search radius.
func (p *IVFRaBitQQueryParams) SetRadius(radius float32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.ivfRabitqQueryParamsSetRadius(p.handle, radius))
}

// GetRadius returns the search radius.
func (p *IVFRaBitQQueryParams) GetRadius() float32 {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return 0
	}
	return api.ivfRabitqQueryParamsGetRadius(p.handle)
}

// SetIsLinear sets the linear search mode.
func (p *IVFRaBitQQueryParams) SetIsLinear(isLinear bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.ivfRabitqQueryParamsSetIsLinear(p.handle, isLinear))
}

// GetIsLinear returns the linear search mode.
func (p *IVFRaBitQQueryParams) GetIsLinear() bool {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return false
	}
	return api.ivfRabitqQueryParamsGetIsLinear(p.handle)
}

// SetIsUsingRefiner sets whether to use refiner.
func (p *IVFRaBitQQueryParams) SetIsUsingRefiner(isUsingRefiner bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.ivfRabitqQueryParamsSetIsUsingRefiner(p.handle, isUsingRefiner))
}

// GetIsUsingRefiner returns whether to use refiner.
func (p *IVFRaBitQQueryParams) GetIsUsingRefiner() bool {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return false
	}
	return api.ivfRabitqQueryParamsGetIsUsingRefiner(p.handle)
}

type FTSQueryParams struct {
	handle unsafe.Pointer
}

func NewFTSQueryParams(defaultOperator string) *FTSQueryParams {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	opBuf, cOp := optionalCString(defaultOperator)
	handle := api.ftsQueryParamsCreate(cOp)
	runtime.KeepAlive(opBuf)
	if handle == nil {
		return nil
	}
	return &FTSQueryParams{handle: handle}
}

func (p *FTSQueryParams) Destroy() {
	if p != nil && p.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.ftsQueryParamsDestroy(p.handle)
		}
		p.handle = nil
	}
}

func (p *FTSQueryParams) SetDefaultOperator(op string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if p == nil || p.handle == nil {
		return invalidArgumentError("FTS query params is nil")
	}
	defer lockErrorThread()()
	return toError(api.ftsQueryParamsSetOp(p.handle, op))
}

func (p *FTSQueryParams) GetDefaultOperator() string {
	api, err := puregoAPI()
	if err != nil || p == nil || p.handle == nil {
		return ""
	}
	return api.ftsQueryParamsGetOp(p.handle)
}

// SearchQuery represents a vector query operation.
type SearchQuery struct {
	handle unsafe.Pointer
	fts    *FTS
}

func NewSearchQuery() *SearchQuery {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.vectorQueryCreate()
	if handle == nil {
		return nil
	}
	return &SearchQuery{handle: handle}
}

func (q *SearchQuery) Destroy() {
	if q != nil && q.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.vectorQueryDestroy(q.handle)
		}
		q.handle = nil
	}
}

func (q *SearchQuery) SetFieldName(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.vectorQuerySetFieldName(q.handle, name))
}

func (q *SearchQuery) GetFieldName() string {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return ""
	}
	return api.vectorQueryGetFieldName(q.handle)
}

func (q *SearchQuery) SetTopK(topk int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.vectorQuerySetTopK(q.handle, int32(topk)))
}

func (q *SearchQuery) GetTopK() int {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return 0
	}
	return int(api.vectorQueryGetTopK(q.handle))
}

func (q *SearchQuery) SetQueryVector(data []float32) error {
	if len(data) == 0 {
		return invalidArgumentError("query vector cannot be empty")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetQueryVector(q.handle, unsafe.Pointer(&data[0]), uintptr(len(data)*4)))
	runtime.KeepAlive(data)
	return err
}

func (q *SearchQuery) SetFilter(filter string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.vectorQuerySetFilter(q.handle, filter))
}

func (q *SearchQuery) GetFilter() string {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return ""
	}
	return api.vectorQueryGetFilter(q.handle)
}

func (q *SearchQuery) SetIncludeVector(include bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.vectorQuerySetIncludeVector(q.handle, include))
}

func (q *SearchQuery) GetIncludeVector() bool {
	api, err := puregoAPI()
	return err == nil && q != nil && q.handle != nil && api.vectorQueryGetIncludeVector(q.handle)
}

func (q *SearchQuery) SetIncludeDocID(include bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.vectorQuerySetIncludeDocID(q.handle, include))
}

func (q *SearchQuery) GetIncludeDocID() bool {
	api, err := puregoAPI()
	return err == nil && q != nil && q.handle != nil && api.vectorQueryGetIncludeDocID(q.handle)
}

func (q *SearchQuery) SetOutputFields(fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	ptrs, keep := cStringArray(fields)
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetOutputFields(q.handle, unsafe.Pointer(&ptrs[0]), uintptr(len(ptrs))))
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(keep)
	return err
}

func (q *SearchQuery) SetHNSWParams(params *HNSWQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("HNSW query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetHNSWParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SearchQuery) SetIVFParams(params *IVFQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("IVF query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetIVFParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SearchQuery) SetFlatParams(params *FlatQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("Flat query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetFlatParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SearchQuery) SetDiskANNParams(params *DiskANNQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("DiskANN query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetDiskANNParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

// SetIVFRaBitQParams sets the IVF RaBitQ query parameters.
// Ownership of params is transferred to the query on success.
//
// Available since zvec v0.7.0 (c_api: zvec_vector_query_set_ivf_rabitq_params).
func (q *SearchQuery) SetIVFRaBitQParams(params *IVFRaBitQQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("IVF RaBitQ query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetIVFRaBitQParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SearchQuery) SetFTSParams(params *FTSQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("FTS query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.vectorQuerySetFTSParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SearchQuery) SetFTS(fts *FTS) error {
	if fts == nil || fts.handle == nil {
		return invalidArgumentError("FTS payload is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.vectorQuerySetFTS(q.handle, fts.handle))
}

func (q *SearchQuery) GetFTS() *FTS {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return nil
	}
	source := api.vectorQueryGetFTS(q.handle)
	if source == nil {
		return nil
	}
	clone := NewFTS()
	if clone == nil {
		return nil
	}
	if err := clone.SetQueryString(api.ftsGetQueryString(source)); err != nil {
		clone.Destroy()
		return nil
	}
	if err := clone.SetMatchString(api.ftsGetMatchString(source)); err != nil {
		clone.Destroy()
		return nil
	}
	return clone
}

type GroupBySearchQuery struct {
	handle unsafe.Pointer
}

func NewGroupBySearchQuery() *GroupBySearchQuery {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.groupByQueryCreate()
	if handle == nil {
		return nil
	}
	return &GroupBySearchQuery{handle: handle}
}

func (q *GroupBySearchQuery) Destroy() {
	if q != nil && q.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.groupByQueryDestroy(q.handle)
		}
		q.handle = nil
	}
}

func (q *GroupBySearchQuery) SetFieldName(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.groupByQuerySetFieldName(q.handle, name))
}

func (q *GroupBySearchQuery) SetGroupByFieldName(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.groupByQuerySetGroupByFieldName(q.handle, name))
}

func (q *GroupBySearchQuery) SetGroupCount(count uint32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.groupByQuerySetGroupCount(q.handle, count))
}

func (q *GroupBySearchQuery) SetTopkPerGroup(topk uint32) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.groupByQuerySetTopkPerGroup(q.handle, topk))
}

func (q *GroupBySearchQuery) SetQueryVector(data []float32) error {
	if len(data) == 0 {
		return invalidArgumentError("query vector cannot be empty")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetQueryVector(q.handle, unsafe.Pointer(&data[0]), uintptr(len(data)*4)))
	runtime.KeepAlive(data)
	return err
}

func (q *GroupBySearchQuery) SetFilter(filter string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.groupByQuerySetFilter(q.handle, filter))
}

func (q *GroupBySearchQuery) SetIncludeVector(include bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.groupByQuerySetIncludeVector(q.handle, include))
}

func (q *GroupBySearchQuery) SetOutputFields(fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	ptrs, keep := cStringArray(fields)
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetOutputFields(q.handle, unsafe.Pointer(&ptrs[0]), uintptr(len(ptrs))))
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(keep)
	return err
}

func (q *GroupBySearchQuery) SetHNSWParams(params *HNSWQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("HNSW query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetHNSWParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *GroupBySearchQuery) SetIVFParams(params *IVFQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("IVF query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetIVFParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

// SetIVFRaBitQParams sets the IVF RaBitQ query parameters.
// Ownership of params is transferred to the query on success.
//
// Available since zvec v0.7.0 (c_api: zvec_group_by_vector_query_set_ivf_rabitq_params).
func (q *GroupBySearchQuery) SetIVFRaBitQParams(params *IVFRaBitQQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("IVF RaBitQ query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetIVFRaBitQParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *GroupBySearchQuery) SetFlatParams(params *FlatQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("Flat query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetFlatParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *GroupBySearchQuery) SetDiskANNParams(params *DiskANNQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("DiskANN query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.groupByQuerySetDiskANNParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

type MultiQuery struct {
	handle unsafe.Pointer
}

func NewMultiQuery() *MultiQuery {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.multiQueryCreate()
	if handle == nil {
		return nil
	}
	return &MultiQuery{handle: handle}
}

func (q *MultiQuery) Destroy() {
	if q != nil && q.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.multiQueryDestroy(q.handle)
		}
		q.handle = nil
	}
}

func (q *MultiQuery) AddSubQuery(sub *SubQuery) error {
	if sub == nil || sub.handle == nil {
		return invalidArgumentError("sub query is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.multiQueryAddSubQuery(q.handle, sub.handle))
}

func (q *MultiQuery) GetSubQueryCount() int {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return 0
	}
	return int(api.multiQueryGetSubQueryCount(q.handle))
}

func (q *MultiQuery) SetTopK(topk int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.multiQuerySetTopK(q.handle, int32(topk)))
}

func (q *MultiQuery) GetTopK() int {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return 0
	}
	return int(api.multiQueryGetTopK(q.handle))
}

func (q *MultiQuery) SetFilter(filter string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.multiQuerySetFilter(q.handle, filter))
}

func (q *MultiQuery) GetFilter() string {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return ""
	}
	return api.multiQueryGetFilter(q.handle)
}

func (q *MultiQuery) SetIncludeVector(include bool) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.multiQuerySetIncludeVector(q.handle, include))
}

func (q *MultiQuery) GetIncludeVector() bool {
	api, err := puregoAPI()
	return err == nil && q != nil && q.handle != nil && api.multiQueryGetIncludeVector(q.handle)
}

func (q *MultiQuery) SetOutputFields(fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	ptrs, keep := cStringArray(fields)
	defer lockErrorThread()()
	err = toError(api.multiQuerySetOutputFields(q.handle, unsafe.Pointer(&ptrs[0]), uintptr(len(ptrs))))
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(keep)
	return err
}

func (q *MultiQuery) SetRerankRRF(rankConstant int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.multiQuerySetRerankRRF(q.handle, int32(rankConstant)))
}

func (q *MultiQuery) SetRerankWeighted(weights []float64) error {
	if len(weights) == 0 {
		return invalidArgumentError("weights cannot be empty")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.multiQuerySetRerankWeighted(q.handle, unsafe.Pointer(&weights[0]), uintptr(len(weights))))
	runtime.KeepAlive(weights)
	return err
}

type SubQuery struct {
	handle unsafe.Pointer
}

func NewSubQuery() *SubQuery {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.subQueryCreate()
	if handle == nil {
		return nil
	}
	return &SubQuery{handle: handle}
}

func (q *SubQuery) Destroy() {
	if q != nil && q.handle != nil {
		if api, err := puregoAPI(); err == nil {
			api.subQueryDestroy(q.handle)
		}
		q.handle = nil
	}
}

func (q *SubQuery) SetNumCandidates(n int) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.subQuerySetNumCandidates(q.handle, int32(n)))
}

func (q *SubQuery) GetNumCandidates() int {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return 0
	}
	return int(api.subQueryGetNumCandidates(q.handle))
}

func (q *SubQuery) SetFieldName(name string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.subQuerySetFieldName(q.handle, name))
}

func (q *SubQuery) GetFieldName() string {
	api, err := puregoAPI()
	if err != nil || q == nil || q.handle == nil {
		return ""
	}
	return api.subQueryGetFieldName(q.handle)
}

func (q *SubQuery) SetQueryVector(data []float32) error {
	if len(data) == 0 {
		return invalidArgumentError("query vector cannot be empty")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetQueryVector(q.handle, unsafe.Pointer(&data[0]), uintptr(len(data)*4)))
	runtime.KeepAlive(data)
	return err
}

func (q *SubQuery) SetSparseVector(indices []uint32, values []float32) error {
	if len(indices) != len(values) {
		return invalidArgumentError("indices and values must have the same length")
	}
	if len(indices) == 0 {
		return invalidArgumentError("sparse vector cannot be empty")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetSparseVector(
		q.handle,
		unsafe.Pointer(&indices[0]),
		unsafe.Pointer(&values[0]),
		uintptr(len(indices)),
	))
	runtime.KeepAlive(indices)
	runtime.KeepAlive(values)
	return err
}

func (q *SubQuery) SetHNSWParams(params *HNSWQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("HNSW query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetHNSWParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SubQuery) SetIVFParams(params *IVFQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("IVF query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetIVFParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SubQuery) SetFlatParams(params *FlatQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("Flat query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetFlatParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SubQuery) SetDiskANNParams(params *DiskANNQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("DiskANN query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetDiskANNParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

// SetIVFRaBitQParams sets the IVF RaBitQ query parameters on the sub-query (takes ownership).
//
// Available since zvec v0.7.0 (c_api: zvec_sub_query_set_ivf_rabitq_params).
// Ownership of params is transferred to the sub-query on success.
func (q *SubQuery) SetIVFRaBitQParams(params *IVFRaBitQQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("IVF RaBitQ query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetIVFRaBitQParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SubQuery) SetFTSParams(params *FTSQueryParams) error {
	if params == nil || params.handle == nil {
		return invalidArgumentError("FTS query params is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	err = toError(api.subQuerySetFTSParams(q.handle, params.handle))
	if err == nil {
		params.handle = nil
	}
	return err
}

func (q *SubQuery) SetFTS(fts *FTS) error {
	if fts == nil || fts.handle == nil {
		return invalidArgumentError("FTS payload is nil")
	}
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	defer lockErrorThread()()
	return toError(api.subQuerySetFTS(q.handle, fts.handle))
}

type FTS struct {
	handle unsafe.Pointer
	owned  bool
}

func NewFTS() *FTS {
	api, err := puregoAPI()
	if err != nil {
		return nil
	}
	handle := api.ftsCreate()
	if handle == nil {
		return nil
	}
	return &FTS{handle: handle, owned: true}
}

func (f *FTS) Destroy() {
	if f != nil && f.handle != nil && f.owned {
		if api, err := puregoAPI(); err == nil {
			api.ftsDestroy(f.handle)
		}
		f.handle = nil
	}
}

func (f *FTS) SetQueryString(query string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if f == nil || f.handle == nil {
		return invalidArgumentError("FTS payload is nil")
	}
	defer lockErrorThread()()
	return toError(api.ftsSetQueryString(f.handle, query))
}

func (f *FTS) GetQueryString() string {
	api, err := puregoAPI()
	if err != nil || f == nil || f.handle == nil {
		return ""
	}
	return api.ftsGetQueryString(f.handle)
}

func (f *FTS) SetMatchString(match string) error {
	api, err := puregoAPI()
	if err != nil {
		return err
	}
	if f == nil || f.handle == nil {
		return invalidArgumentError("FTS payload is nil")
	}
	defer lockErrorThread()()
	return toError(api.ftsSetMatchString(f.handle, match))
}

func (f *FTS) GetMatchString() string {
	api, err := puregoAPI()
	if err != nil || f == nil || f.handle == nil {
		return ""
	}
	return api.ftsGetMatchString(f.handle)
}

type zvecString struct {
	data     unsafe.Pointer
	length   uintptr
	capacity uintptr
}

type zvecStringArray struct {
	strings unsafe.Pointer
	count   uintptr
}

func optionalCString(value string) ([]byte, unsafe.Pointer) {
	if value == "" {
		return nil, nil
	}
	buf := nullTerminatedBytes(value)
	return buf, unsafe.Pointer(&buf[0])
}

func readZvecStringArray(ptr unsafe.Pointer) []string {
	array := (*zvecStringArray)(ptr)
	if array == nil || array.strings == nil || array.count == 0 {
		return nil
	}
	out := make([]string, int(array.count))
	elemSize := unsafe.Sizeof(zvecString{})
	for i := uintptr(0); i < array.count; i++ {
		item := (*zvecString)(unsafe.Pointer(uintptr(array.strings) + i*elemSize))
		if item.data != nil && item.length > 0 {
			out[i] = string(unsafe.Slice((*byte)(item.data), int(item.length)))
		}
	}
	return out
}

func nullTerminatedBytes(value string) []byte {
	buf := make([]byte, len(value)+1)
	copy(buf, value)
	return buf
}

func cStringArray(values []string) ([]unsafe.Pointer, []byte) {
	ptrs := make([]unsafe.Pointer, len(values))
	totalBytes := len(values)
	for _, value := range values {
		totalBytes += len(value)
	}
	buffer := make([]byte, totalBytes)
	offset := 0
	for index, value := range values {
		ptrs[index] = unsafe.Pointer(&buffer[offset])
		offset += copy(buffer[offset:], value) + 1
	}
	return ptrs, buffer
}
